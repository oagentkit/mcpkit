// Package mcp MCP 工具池：MCP server 连接管理 → eino tool.BaseTool（对齐 eino-ext
// components/tool/mcp 的能力面，补连接生命周期与白名单池化）。
//
// 定位（对应 Argus design §9.2 方向 A）：R3/builtin agent 需要 diff 之外的上下文
// 时，把外部 MCP server 的工具挂进 agent 工具表（工单系统/内部文档/linter 等）。
//
// 用法：
//
//	pool := mcp.NewPool(
//	    mcp.ServerConfig{Name: "docs", URL: "http://docs.svc/mcp",
//	        Headers: map[string]string{"Authorization": "Bearer " + tok}},
//	    mcp.ServerConfig{Name: "lint", Command: []string{"lint-mcp", "serve"}},
//	)
//	defer pool.Close(context.Background())
//	res, err := pool.Tools(ctx, []mcp.ToolSpec{{Server: "docs", Allow: []string{"search_docs"}}})
//	// res.Tools = 装配成功的工具；res.Failed = 被容忍的失败面（server → 原因）
//
// 安全模型：stdio 子进程环境走白名单透传（绝不继承密钥，经 procx.ChildEnv
// 单一纪律）；工具白名单按 spec 收敛（未声明的 server/工具不暴露给 agent）。
package mcp

import (
	"context"
	"errors"
	"fmt"
	"github.com/oekit/concurrency/async"
	"github.com/oekit/concurrency/fanout"
	"os/exec"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/oekit/concurrency/singleflight"

	pkgprocx "github.com/oekit/pkg/procx"
)

// DefaultTimeout 连接与初始化的缺省超时。
const DefaultTimeout = 30 * time.Second

// ServerConfig 单个 MCP server 连接声明。
// stdio（Command 非空）与 HTTP（URL 非空）二选一；都空视为无效配置（跳过并告警）。
type ServerConfig struct {
	// Name 逻辑名：ToolSpec.Server 引用。
	Name string
	// Command stdio 传输：可执行 + 参数（子进程由本包启动与回收）。
	Command []string
	// Env stdio 子进程环境白名单：条目为纯变量名（如 "GITHUB_TOKEN"）时按名从
	// 当前进程透传；含 "=" 时按 KEY=VALUE 字面透传。未列出的变量一律不继承
	// （基础集见 procx.ChildEnv），防止本进程密钥泄漏给外部 MCP server。
	Env []string
	// Dir stdio 子进程工作目录（空=继承本进程 cwd，oagentkit/mcpkit#51）。
	// 有工作目录需求的 server 此前被迫 `sh -c 'cd %s && exec …'` 包装并自扛
	// 全量 shell 转义（注入面）；设 Dir 则不经 shell 直 exec。
	Dir string
	// URL HTTP 传输（streamable http）。
	URL string
	// Headers HTTP 请求头（如 Bearer 鉴权）。
	Headers map[string]string
	// Timeout 连接 + Initialize 超时（默认 30s）。作用于建连期（dial +
	// Initialize 的 ctx 预算），**同时兼作目录列举（tools/list）预算**
	//（catalogFor 以 cfg.timeoutOr(DefaultTimeout) 作为 listTools 的 ctx 超时，
	// 预算到期即摘除连接重建；oagentkit/mcpkit#247）。不约束后续 tools/call
	// 等请求——HTTP 传输的每请求兜底见 RequestTimeout，stdio 调用兜底见
	// CallTimeout。
	Timeout time.Duration
	// RequestTimeout HTTP 传输的单请求兜底上限（默认 10 分钟）。mcp-go 的
	// WithHTTPTimeout 直接设 httpClient.Timeout、作用于该连接的每一次请求
	// （含 tools/call）——此前误用连接级 Timeout（30s）会让任何长工具调用
	// 在 HTTP 传输下永远失败（v0.10.29 审计修复）；工具调用的正常时长控制
	// 归调用方 ctx，这里只是挂死兜底。stdio 不受本项影响（传输层无此机制）
	// ——stdio 侧的工具调用兜底见 CallTimeout。
	RequestTimeout time.Duration
	// CallTimeout stdio 工具调用的单请求兜底预算（缺省 10 分钟；≤ 0 = 取缺省）。
	//
	// 为什么单独一个口（oagentkit/mcpkit#186）：HTTP 传输层已有每请求兜底
	// （RequestTimeout——mcp-go 的 WithHTTPTimeout 作用于该连接的每次请求，
	// 含 tools/call），而 **stdio 传输层没有**：挂死的 server（进程活着但不应答）
	// 会让 tools/call 永久阻塞——宿主把工具挂进 ReAct 循环时通常给无 deadline
	// 的 ctx ⇒ 该调用永不返回；且在途登记（inFlight）持续挂着 ⇒ 闲置回收
	// （ReapIdle）永远跳过这条连接 ⇒ 连接既不被回收也无任何可观测信号。
	// 池内「每请求兜底」纪律此前只修了一半（HTTP 侧 v0.10.29 审计修复）。
	//
	// 生效范围：**仅 stdio**（Command 非空）——HTTP 路径的兜底仍归
	// RequestTimeout，本层不叠加（HTTP 路径行为不变）。
	CallTimeout time.Duration
	// ProbeTimeout 探活（PingServer）独立预算（默认 5s；租约面 lease.go——
	// 探活是轻量协议 ping，不该吃连接级 30s 预算）。
	ProbeTimeout time.Duration
	// OAuth URL 模式 OAuth2 客户端配置（批次五十六 C，对标 ZCode oauth 全栈；
	// 仅 URL 传输生效）。非 nil 时 dial 走 NewOAuthStreamableHttpClient——401 触发
	// client.OAuthAuthorizationRequiredError（errors.As 可穿透池的 %w 包装），
	// 调用方经 client.GetOAuthHandler 取 handler 驱动授权码+PKCE 流程；
	// TokenStore 由调用方提供（进程内缓存失效后重 dial 仍能取回已授权 token）。
	OAuth *OAuthClientConfig
	// ClientInfo 自定义 initialize 客户端身份（oagentkit/mcpkit#150；nil = 缺省
	// mcpkit@包版本，见 mcp.Version）。server 侧按 initialize 的 ClientInfo 归因
	// 连接方——宿主自带身份（平台名/版本）时以此为准，本池不覆盖。
	ClientInfo *mcp.Implementation
}

// OAuthClientConfig URL 传输的 OAuth2 装配输入（映射 mcp-go client.OAuthConfig；
// TokenStore 必填——缺省会落内存 store，进程内自愈场景重连后丢授权态）。
type OAuthClientConfig struct {
	ClientID     string // 空=依赖 IdP DCR（handler.RegisterClient 由调用方驱动）
	ClientSecret string
	Scopes       []string
	MetadataURL  string // 空=从 base URL .well-known 发现
	RedirectURI  string // 授权回调落点（无头服务端=固定平台端点）
	TokenStore   client.TokenStore
}

// ToolSpec 工具白名单：某 server 的哪些工具暴露给 agent。
type ToolSpec struct {
	// Server ServerConfig.Name。
	Server string
	// Allow 工具名白名单。
	//
	// ⚠️ **破坏式变更**（v0.9.0）：**空 = 不授予任何工具**（缺省拒绝）。
	// 此前空 = 该 server 的**全部**工具——而这个默认值在配置里**不可见**：
	// 一份 `allow: []` 看起来像「没限制」，实际是把该 server 的全部工具
	// （含删除/执行类破坏性工具）都授予了模型，最小权限的责任整个落到了下游
	// （下游只能靠事后门禁兜——那时配置已生效、模型已拿到工具）。
	//
	// 要「全给」必须**显式**写：AllowAll: true，或 Allow 里含 "*"。
	Allow []string
	// AllowAll 显式授予该 server 的全部工具（缺省拒绝的对立面，必须写在配置里）。
	//
	// 与 Allow 里的 "*" 等价；同时存在时以本字段为准（Allow 被忽略）。
	AllowAll bool
}

// allowAllWildcard 白名单里的通配符：显式「全给」。
const allowAllWildcard = "*"

// grantsAll 该 spec 是否显式授予全部工具。
//
// **破坏式变更**（v0.9.0）：空 Allow **不再**等于「全部」——缺省是拒绝。
// 全给必须显式：AllowAll 为真，或 Allow 里含 "*"。
func (s ToolSpec) grantsAll() bool {
	if s.AllowAll {
		return true
	}
	return slices.Contains(s.Allow, allowAllWildcard)
}

// Pool MCP 连接池：lazy 建连（首次 Tools 时）、连接缓存复用、Close 全量回收。
// 闲置回收/探活租约面见 lease.go（ReapIdle/StartIdleReaper/PingServer）。
//
// 生命周期 API（oagentkit/mcpkit#63）：Close 全量断连（立即）；Drain 停机收口
// （拒新→等在飞→断连）；CloseServer 按 server 断连（热换装旧连接的确定性
// 处置路径——**热替换语义**：换装旧池时若仍持有其装配的工具引用走 Drain，
// 否则 Close；闲置回收只是兜底，不是热换装的处置契约）。
type Pool struct {
	// mu 护生命周期与 per-server 状态表（closed/cfgs/conns/reaping）。
	// 单 server 的连接/目录/闲置/在途拆到 connState 自锁——Tools 跨 server
	// 并行后，原先一把大锁会把不同 server 的 cache-hit/touch 全串行。
	mu sync.Mutex
	// closed 置位后拒绝新建连接（Close 与在途建连并发时，新连接会被立即关闭，
	// 不产生泄漏）。Close 后池不可复用。
	closed bool
	cfgs   map[string]ServerConfig
	conns  map[string]*connState
	// dialGroup 同 server 并发建连收敛：N 路并发只拨一条（stdio 场景避免
	// 子进程惊群），其余复用 first 成果。
	dialGroup singleflight.Flight[client.MCPClient]
	// cbMu 保护宿主回调队列与 drainer 角色（不罩回调执行本身）：回调在池锁外
	// 串行执行，重入/并发触发先入队由当前 drainer 排空（oagentkit/mcpkit#212）。
	cbMu       sync.Mutex
	cbDraining bool
	cbQueue    []func()
	// reaping 闲置回收循环在跑标志（StartIdleReaper 置位防重复启动；Close
	// 复位）。循环本体挂 baseCtx——Close 收口 baseCtx 即停轮，无须独立信号。
	reaping bool
	// baseCtx 连接生命周期 ctx（NewPool 建、Close 收口）：stdio transport 的
	// 存活期 ctx 与 client 的双向 handler 注册共用——不得绑在拨号预算 cctx 上
	//（dialAndRegister 返回即 cancel，绑上去会让带外 server→client 请求全部
	// 撞已取消 ctx；第八轮审计）。
	baseCtx    context.Context
	baseCancel context.CancelFunc
	// OnError 建连/列举失败回调（nil 安全）。返回错误不中断其余 server——
	// 部分失败容忍：可用的工具照常返回，失败的 server 由调用方经钩子观测。
	// 语义面：**只发真失败**——闲置回收是设计内行为（被回收的 server 下次
	// 调用透明重建，ReapIdle doc），不经本回调（oagentkit/mcpkit#149：此前
	// 借道 OnError，按失败率消费的宿主错误面被设计内事件灌满）；回收观测走
	// OnReap。
	//
	// 并发/重入契约（oagentkit/mcpkit#212）：回调在池锁**外**串行执行——回调
	// 内可安全回查池 API（如 Tools/ReapIdle），不会自死锁（对齐 #75
	// DisclosureGate 锁外激活器处置）；回调内/并发触发的通知先入队，由当前
	// drainer 在当前回调结束后依次排空，宿主无需自行同步。
	OnError func(server string, err error)
	// RequestMeta 每笔工具调用 _meta 注入来源（nil 安全；批次五十六 B，对标 ZCode
	// request-context）。metaFn 在调用方 ctx 上取值，池不感知业务键；经 metaClient
	// 装饰器注入 req.Params.Meta（见 meta.go）。返回 nil/空 = 不注入。
	RequestMeta func(ctx context.Context) map[string]any
	// Elicitation server→client 征集输入处理器（mcp-go v1.1 SEP-2322）：工具执行中
	// server 反向请求补充输入（表单/URL 模式）时回调；nil 时该类请求得到
	// "no elicitation handler configured" 错误（调用失败呈现，与不声明能力的服务端
	// 行为一致）。池级单点——建连/自愈 redial/Initialize 能力声明共用。
	ElicitationHandler client.ElicitationHandler
	// OnWarn 装配期软告警回调（nil 安全；oagentkit/mcpkit#47）：ToolSpec 既无
	// Allow 也无 AllowAll 时该 server 零工具授予（deny by default）——存量配置
	// 升级后静默「能对话但无工具可调」。告警点名 server 与后果；与 OnError
	// 同一边界：池锁外串行、可回查池 API（oagentkit/mcpkit#212）。
	OnWarn func(server, msg string)
	// OnReap 闲置回收回调（nil 安全；oagentkit/mcpkit#149）：ReapIdle/
	// StartIdleReaper 回收闲置连接时发射（idle = 触发回收的闲置阈值）。
	// 回收是**设计内行为**（下次调用透明重建，非失败），与 OnError（真失败）
	// 分通道——按失败率消费 OnError 的宿主不再被回收事件灌满错误面；想观测
	// 回收节奏（调 maxIdle/interval）的宿主用本通道。与 OnError/OnWarn 同一
	// 边界：池锁外串行、可回查池 API（oagentkit/mcpkit#212）。
	OnReap func(server string, idle time.Duration)
	// TextResult 工具调用结果剥壳（oagentkit/mcpkit#39）：true 时 InvokableRun
	// 返回剥壳后的**文本内容**（UnwrapMCPText：content[].text 优先，回落
	// structuredContent）而非完整 CallToolResult JSON 信封——宿主把返回值
	// 直接喂给 LLM/前端（tool.Tool 的文本惯例）时开这一档。缺省 false 保持
	// eino-ext toolHelper 同口径（信封原样返回，宿主自行剥壳——需要完整
	// structuredContent/isError 元数据的消费方靠它）。
	//
	// 池级装配开关（装配期置定，Tools() 之后改不追溯已装配工具）；isError
	// 的 ToolResultError 上抛两档同型，不受本开关影响。
	TextResult bool
	// MaxConcurrentDials Tools 装配扇出的池级并发上限（oagentkit/mcpkit#49）：
	// 扇出此前并发 = server 数——N 个 stdio server 同时拉起子进程即 fork 风暴
	// （批量重装配/reload 场景资源尖刺无约束）。<=0 取 DefaultMaxConcurrentDials。
	MaxConcurrentDials int
	// dialFn 建连替身注入口（白盒测试专用，生产恒 nil）：非 nil 时替代 dial
	// 的 stdio/http 分派——自愈两连断回归（oagentkit/mcpkit#88）需要让 redial
	// 的重新建连落到编排型假体上，不注替身就只能拿真实子进程/网络做测试。
	dialFn func(ctx context.Context, cfg ServerConfig) (client.MCPClient, transport.Interface, error)
}

// DefaultMaxConcurrentDials 装配扇出缺省并发（保守值：stdio 子进程拉起是
// 重操作，池级闸防 fork 风暴；per-server 建连另有 singleflight 收敛）。
const DefaultMaxConcurrentDials = 4

// connState 单 server 连接侧状态（自锁：不同 server 的调用互不阻塞）。
type connState struct {
	mu       sync.Mutex
	cli      client.MCPClient
	lastUsed time.Time // 建连/取工具/探活成功/调用结束
	inFlight int       // 在途工具调用（ReapIdle 跳过）
	catalog  []toolEntry
	modern   bool
	// protoVersion 协商协议版本（Initialize 后可知；raw 目录通道的现代协议
	// _meta/头双写依据。v0.12.5）。
	protoVersion string
	// tr transport 句柄（dial 登记一次后只读——目录 raw 通道用；测试注入的 cli
	// 无此句柄=nil，listTools 自动回落类型化通道）。
	tr transport.Interface
}

// NewPool 创建连接池（建连延后到 Tools 调用时——允许启动期 MCP server 未就绪）。
// Name 为空的配置忽略；重名保留先到者（后者忽略）——配置错误尽早收敛为确定性
// 行为而非静默覆盖。
//
// 缺省客户端身份（oagentkit/mcpkit#150）：initialize 自报 mcpkit@包版本
// （mcp.Version，发版经 ldflags 注入；server 侧按 ClientInfo 归因连接方）。
// 宿主自带身份时按 server 配置 ServerConfig.ClientInfo 覆写。
func NewPool(cfgs ...ServerConfig) *Pool {
	baseCtx, cancel := context.WithCancel(context.Background())
	p := &Pool{cfgs: map[string]ServerConfig{}, conns: map[string]*connState{},
		baseCtx: baseCtx, baseCancel: cancel}
	for _, c := range cfgs {
		if c.Name == "" {
			continue
		}
		if _, dup := p.cfgs[c.Name]; !dup {
			p.cfgs[c.Name] = c
		}
	}
	return p
}

// connLocked 取/建 server 状态（调用方须持 p.mu）。
func (p *Pool) connLocked(name string) *connState {
	c := p.conns[name]
	if c == nil {
		c = &connState{}
		p.conns[name] = c
	}
	return c
}

// conn 取 server 状态（不建；无则 nil）。
func (p *Pool) conn(name string) *connState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.conns[name]
}

// connLockedOrNil 取/建 server 状态；池已关闭返回 nil。
func (p *Pool) connLockedOrNil(name string) *connState {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	return p.connLocked(name)
}

// Servers 返回全部配置的 server 名（字母序，可观测用）。
func (p *Pool) Servers() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	names := make([]string, 0, len(p.cfgs))
	for n := range p.cfgs {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// ToolsResult Tools 的结果面（v0.10.38 破坏式：此前返回 []BaseTool，部分失败只
// 经 OnError 侧面观测——调用方在返回值层面无法区分「失败被容忍」与「真的没
// 工具」，只能把失败当空表静默降级）。
type ToolsResult struct {
	// Tools 装配成功的工具（跨 server 并行拉取，按 specs 序稳定）。
	//
	// ⚠️ 这是**跨 server 的扁平列表**：拿到的工具没有「它来自哪个 server」的
	// 结构化归属（工具名虽带 server 命名空间，但那是模型侧的名字，不是归属面）。
	// 要按 server 取用走 ByServer；要按 server+名字取单个走 Pool.Tool。
	Tools []tool.BaseTool
	// ByServer server → 该 server 装配出的工具（按目录序）。
	//
	// 它是「工具归属」的结构化面——不让调用方靠位置假设（res.Tools[0]）去猜
	// 某个工具来自哪个 server。空 = 没有工具。
	ByServer map[string][]tool.BaseTool
	// Failed server → 被容忍的失败原因（建连/列举失败、白名单无一命中、
	// 入参 schema 转换失败——mcpkit#134）。建连/列举失败的连接已摘除，下次
	// 调用透明重建；schema 转换失败是 server 声明面本身的坏（目录照常缓存，
	// 每次装配同错），不摘连接。空 = 全部成功。OnError 仍发射同源通知
	// （遥测钩子），失败面的程序化消费一律走这里。
	Failed map[string]error
}

// Tools 按 spec 白名单返回 eino 工具与失败面（跨 server 并行拉取）。
// spec.Server 未配置 → 报错（配置错误应显式暴露）；server 建连/列举失败 →
// 容忍：记入 Failed（同时经 OnError 发射），可用工具照常返回——列举失败视为
// 该连接失效，已从缓存摘除关闭（server 崩溃后下次调用自动重建）。
// OAuth 授权必需错误 fail-fast 直通（错误返回，不进 Failed）。
func (p *Pool) Tools(ctx context.Context, specs []ToolSpec) (ToolsResult, error) {
	// 先全量校验：配置错误是调用方 bug，不应半路并行半路报错。
	// cfgs 读持 p.mu（与其余读路径同纪律——当前生产无写者，但任何未来的
	// 配置更新 API 都不应把这里变成 data race）
	// 「未命中」用独立下标哨兵（mcpkit#114）：空串兼作「无缺失」哨兵时，
	// spec.Server=="" 的未配置引用会静默跳过校验，零值 cfg 流到 stdio/http
	// 前置校验，报出与真因（名字填空了）无关的错误。
	p.mu.Lock()
	missingIdx := -1
	cfgs := make([]ServerConfig, len(specs))
	for i, spec := range specs {
		cfg, ok := p.cfgs[spec.Server]
		if !ok {
			missingIdx = i
			break
		}
		cfgs[i] = cfg
	}
	p.mu.Unlock()
	if missingIdx >= 0 {
		return ToolsResult{}, fmt.Errorf("mcp: ToolSpec 引用未配置的 server %q（已配置: %v）",
			specs[missingIdx].Server, p.Servers())
	}
	// stdio/http 二选一前置校验（第九轮挂账落地）：此前要到 dial 期才暴露，
	// 经 OnError 容忍后难以排查；配置错误在这里一次性显式报出
	for i, spec := range specs {
		if cfgs[i].Name == "" {
			continue
		}
		if len(cfgs[i].Command) == 0 && cfgs[i].URL == "" {
			return ToolsResult{}, fmt.Errorf("mcp: server %q stdio（command）与 http（url）均未配置", spec.Server)
		}
		if len(cfgs[i].Command) > 0 && cfgs[i].URL != "" {
			return ToolsResult{}, fmt.Errorf("mcp: server %q 同时配置了 command 与 url（二选一）", spec.Server)
		}
	}

	// 扇出收编 fanout.Map（concurrency v0.22.0 落地）：结果按 specs 顺序归位、
	// 项内 panic 收编为该 server 的失败项——旧 GoSafe 手搓版把 panic 吞进全局
	// 兜底，该 server 的工具既不进 Tools 也不进 Failed（静默消失）；现在显式
	// 入 Failed 并补发 OnError，与容忍失败同源通知
	type fanoutItem struct {
		cfg  ServerConfig
		spec ToolSpec
	}
	items := make([]fanoutItem, len(specs))
	for i := range specs {
		items[i] = fanoutItem{cfg: cfgs[i], spec: specs[i]}
	}
	dials := p.MaxConcurrentDials
	if dials <= 0 {
		dials = DefaultMaxConcurrentDials
	}
	if dials > len(items) {
		dials = len(items)
	}
	perServer, ferr := fanout.Map(ctx, items, dials, func(_ context.Context, it fanoutItem) ([]tool.BaseTool, error) {
		tools, err := p.toolsForSpec(ctx, it.cfg, it.spec)
		if err == nil {
			return tools, nil
		}
		// oauth/取消分类按失败当时的 ctx 判定——fanout.Map 的汇总在全部项
		// 结束之后，届时 ctx 已凉，事后判会把取消前的真实失败误判成取消；
		// 项内打标，汇总侧拆包
		if client.IsOAuthAuthorizationRequiredError(err) {
			return nil, &oauthRequiredError{err}
		}
		if cerr := ctx.Err(); cerr != nil {
			return nil, &callerCanceledError{cerr}
		}
		return nil, err // 失败已在 toolsForSpec 内经 OnError 发射、连接已摘除
	})
	var (
		oauthErr error
		ctxFatal error // 调用方取消：本地取消不得记成 server 失败
		failed   = map[string]error{}
	)
	if ferr != nil {
		var fe *fanout.Error
		if errors.As(ferr, &fe) {
			for _, f := range fe.Failed {
				it := items[f.Index]
				err := f.Err
				var oe *oauthRequiredError
				if errors.As(err, &oe) {
					if oauthErr == nil {
						// 多 server 同时 oauth 失败取 specs 序首个（旧版为完成序）
						oauthErr = oe.err
					}
					continue
				}
				var ce *callerCanceledError
				if errors.As(err, &ce) {
					if ctxFatal == nil {
						ctxFatal = ce.err
					}
					continue
				}
				// ctx 已凉时未起跑的项由 fanout 直接记为裸 ctx 错误（不经
				// 项内 fn 打标）——同归取消桶，不记成 server 失败
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					if ctxFatal == nil {
						ctxFatal = err
					}
					continue
				}
				var pe *async.PanicError
				if errors.As(err, &pe) {
					// %w 包载体（而非 %v pe.Value）：error 型 panic 经
					// *PanicError.Unwrap 保留身份链，errors.Is/As 可穿透；文案同时
					// 保留 PanicError 的 %T 类型段（oagentkit/mcpkit#243）。
					err = fmt.Errorf("mcp: server %q 工具装配 panic: %w", it.cfg.Name, pe)
					p.notifyError(it.cfg.Name, err)
				}
				failed[it.cfg.Name] = err
			}
		}
	}
	if oauthErr != nil {
		return ToolsResult{}, oauthErr
	}
	var out []tool.BaseTool
	byServer := map[string][]tool.BaseTool{}
	for i, t := range perServer {
		out = append(out, t...)
		if len(t) == 0 {
			continue
		}
		name := cfgs[i].Name
		byServer[name] = append(byServer[name], t...)
	}
	if len(out) == 0 && ctxFatal != nil {
		// 缓存冷 + ctx 取消：调用方拿到 (空表, nil) 会把取消当"server 没有
		// 工具"静默降级；缓存热时同样的已取消 ctx 走快路径正常返回，两种
		// 形态行为须一致（第六轮审计）
		return ToolsResult{}, ctxFatal
	}
	if len(byServer) == 0 {
		byServer = nil
	}
	if len(failed) == 0 {
		failed = nil
	}
	return ToolsResult{Tools: out, ByServer: byServer, Failed: failed}, nil
}

// Tool 按 server + 工具名取**单个**工具。
//
// 「取不到」是**显式错误**，不是静默降级：此前调用方只能写 `res.Tools[0]`
// 这种**位置假设**——Allow 给多个工具时取到的可能是另一个工具，server 列举
// 部分失败时同样可能取错，而这两种失效都是**静默**的（调用成功、调的是别的工具）。
//
// name 可写**原始工具名**（server 内）或带 server 的全名（"server.tool"）——
// 与白名单的两种写法一致。
func (p *Pool) Tool(ctx context.Context, server, name string) (tool.BaseTool, error) {
	res, err := p.Tools(ctx, []ToolSpec{{Server: server, Allow: []string{name}}})
	if err != nil {
		return nil, err
	}
	switch len(res.Tools) {
	case 1:
		return res.Tools[0], nil
	case 0:
		if ferr, ok := res.Failed[server]; ok {
			return nil, fmt.Errorf("mcp: 取 server %q 的工具 %q 失败: %w", server, name, ferr)
		}
		return nil, fmt.Errorf("mcp: server %q 没有工具 %q", server, name)
	default:
		return nil, fmt.Errorf("mcp: server %q 的工具 %q 匹配到 %d 个（工具名应唯一）", server, name, len(res.Tools))
	}
}

// oauthRequiredError / callerCanceledError Tools 扇出的项内分类标记：oauth
// 授权态与调用方取消要在失败当时按 ctx.Err() 判定（fanout.Map 的汇总在全部
// 项结束之后，届时 ctx 已凉）——项内包一层标记，汇总侧 errors.As 拆包后按
// 原始错误入 Failed / 上抛。
type oauthRequiredError struct{ err error }

func (e *oauthRequiredError) Error() string { return e.err.Error() }
func (e *oauthRequiredError) Unwrap() error { return e.err }

type callerCanceledError struct{ err error }

func (e *callerCanceledError) Error() string { return e.err.Error() }
func (e *callerCanceledError) Unwrap() error { return e.err }

// toolsForSpec 单 spec 的建连→列目录→装配（Tools 的并发单元）。
// 返回 error：OAuth 授权态（调用方 fail-fast）或被容忍的失败（调用方记入
// ToolsResult.Failed；OnError 已发射同源通知）。
func (p *Pool) toolsForSpec(ctx context.Context, cfg ServerConfig, spec ToolSpec) ([]tool.BaseTool, error) {
	cli, err := p.client(ctx, cfg)
	if err != nil {
		if client.IsOAuthAuthorizationRequiredError(err) {
			return nil, err
		}
		p.notifyError(cfg.Name, err)
		return nil, err
	}
	entries, err := p.catalogFor(ctx, cfg, cli)
	if err != nil {
		if client.IsOAuthAuthorizationRequiredError(err) {
			return nil, err
		}
		p.notifyError(cfg.Name, err)
		return nil, err
	}
	// 零授予软告警（oagentkit/mcpkit#47）：空 Allow 且未 AllowAll = 0 个工具
	// 是**文档化语义**（deny by default），但存量配置升级后的静默 0 工具
	// 排查方向完全不在配置面——装配期经 OnWarn 点名（grantAll 显式形态与
	// 带白名单形态不告警）。
	if len(spec.Allow) == 0 && !spec.grantsAll() {
		p.notifyWarn(cfg.Name, "spec 既无 Allow 也未 AllowAll：该 server 授予 0 个工具（deny by default）；确认是本意请写 AllowAll: true")
	}
	tools, aerr := p.assembleTools(cfg, spec, cli, entries)
	if aerr != nil {
		// 入参 schema 转换失败（mcpkit#134）：坏 schema 不得带零约束假契约上
		// 模型面——与建连/列举失败同处置：OnError 发射 + 记入 Failed，该
		// server 的工具面整体不暴露（对齐 eino-ext 硬失败口径）。
		p.notifyError(cfg.Name, aerr)
		return nil, aerr
	}
	// Allow 白名单全部未命中（拼写错误等）：转换层静默返回空表——经 OnError
	// 告警并记入 Failed，避免 agent 拿到空工具表却无从排查
	// （显式「全给」时不算：一台没有工具的 server 就是 0 个，不是白名单打错）
	if len(tools) == 0 && len(spec.Allow) > 0 && !spec.grantsAll() {
		err := fmt.Errorf("mcp: %s 白名单 %v 无一命中（返回 0 个工具）", cfg.Name, spec.Allow)
		p.notifyError(cfg.Name, err)
		return nil, err
	}
	return p.wrapSelfHeal(ctx, cfg, spec, cli, tools), nil
}

// assembleTools 目录条目 → eino 工具 + 在途登记（leaseUse 注入）单源：初始装配
// （toolsForSpec）与自愈 redial（selfHealRedial）共用。此前 redial 路径裸
// convTools——lease 注入漏迁移，自愈重试期间 inFlight==0，重试时长超过
// maxIdle 时连接可被闲置回收（第六轮审计）。leaseUse 是唯一带 lease 的装配点，
// 双路径手工对齐的漂移面就此消除。
//
// 入参 schema 转换失败返回 error（mcpkit#134）：整批不装配——调用方按
// 既有失败面处置（初始装配记入 Failed + OnError；redial 直接回错）。
func (p *Pool) assembleTools(cfg ServerConfig, spec ToolSpec, cli client.MCPClient, entries []toolEntry) ([]tool.BaseTool, error) {
	tools, err := convTools(cli, entries, spec.Allow, spec.grantsAll(), cfg.Name, p.TextResult)
	if err != nil {
		return nil, err
	}
	lease := p.leaseUse(cfg.Name)
	callTimeout := cfg.stdioCallTimeout()
	for _, t := range tools {
		if it, ok := t.(*invokableTool); ok {
			it.lease = lease
			// 调用兜底预算（oagentkit/mcpkit#186）：与 lease 同点装配——初始
			// 装配与自愈 redial 共用本函数，预算不漏迁移。
			it.callTimeout = callTimeout
		}
	}
	return tools, nil
}

// wrapSelfHeal 调用期自愈（批次五十）：自愈层在最外（传输层死亡重连重试），
// 业务错误（isError:true）仍由 errorAsObservation 层转观察回喂 LLM。
func (p *Pool) wrapSelfHeal(ctx context.Context, cfg ServerConfig, spec ToolSpec, cli client.MCPClient, tools []tool.BaseTool) []tool.BaseTool {
	var out []tool.BaseTool
	for _, w := range WrapErrorAsObservation(tools) {
		if it, ok := w.(tool.InvokableTool); ok {
			info, ierr := it.Info(ctx)
			if ierr != nil {
				out = append(out, w)
				continue
			}
			out = append(out, &selfHealTool{
				name:   info.Name,
				inner:  it,
				redial: p.selfHealRedial(cfg, spec, info.Name),
			})
			continue
		}
		out = append(out, w)
	}
	return out
}

// emitCallback 串行执行宿主回调（oagentkit/mcpkit#212）。
//
// 此前 notify* 在 errMu 持锁下调回调且 sync.Mutex 不可重入：回调内回查池 API
// （Tools/expandServerEnv 等再次走到 notify*）确定性自死锁。现在回调一律在池
// 锁外执行；当前已有 drainer 时（回调重入或并发触发）通知先入队并返回，由
// drainer 在当前回调结束后依次排空——重入不等待自身、并发调用仍严格串行。
func (p *Pool) emitCallback(fn func()) {
	p.cbMu.Lock()
	p.cbQueue = append(p.cbQueue, fn)
	if p.cbDraining {
		p.cbMu.Unlock()
		return
	}
	p.cbDraining = true
	p.cbMu.Unlock()
	p.drainCallbacks()
}

// drainCallbacks 依次排空回调队列；panic 时复位 drainer 角色后再上抛，
// 避免队列永久滞留。
func (p *Pool) drainCallbacks() {
	defer func() {
		if r := recover(); r != nil {
			p.cbMu.Lock()
			p.cbDraining = false
			p.cbMu.Unlock()
			panic(r)
		}
	}()
	for {
		p.cbMu.Lock()
		if len(p.cbQueue) == 0 {
			p.cbQueue = nil
			p.cbDraining = false
			p.cbMu.Unlock()
			return
		}
		fn := p.cbQueue[0]
		p.cbQueue = p.cbQueue[1:]
		p.cbMu.Unlock()
		fn()
	}
}

// notifyWarn 发射 OnWarn（锁契约见 emitCallback / OnWarn doc）。
func (p *Pool) notifyWarn(server, msg string) {
	cb := p.OnWarn
	if cb == nil {
		return
	}
	p.emitCallback(func() { cb(server, msg) })
}

// notifyError 发射 OnError（锁契约见 emitCallback / OnError doc）。
func (p *Pool) notifyError(server string, err error) {
	cb := p.OnError
	if cb == nil {
		return
	}
	p.emitCallback(func() { cb(server, err) })
}

// notifyReap 发射 OnReap（锁契约见 emitCallback / OnReap doc）。
// 闲置回收经本通道发射（oagentkit/mcpkit#149）：设计内行为不污染错误面。
func (p *Pool) notifyReap(server string, idle time.Duration) {
	cb := p.OnReap
	if cb == nil {
		return
	}
	p.emitCallback(func() { cb(server, idle) })
}

// client 获取（lazy 建连 + 缓存）。失败时不缓存——下次调用重试。
func (p *Pool) client(ctx context.Context, cfg ServerConfig) (client.MCPClient, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, ErrPoolClosed
	}
	st := p.connLocked(cfg.Name)
	p.mu.Unlock()

	st.mu.Lock()
	if st.cli != nil {
		st.lastUsed = time.Now()
		cli := st.cli
		st.mu.Unlock()
		return cli, nil
	}
	st.mu.Unlock()

	// 同 server 并发建连收敛到一条：stdio 场景原先 N 路并发各起一个子进程，
	// 双检后 N-1 条立刻关掉——惊群 + 进程抖动。singleflight 内完成 dial+Initialize+登记。
	// DoChan 内部对 leader 做 WithoutCancel：连接是池共享资源，不应被先到调用方的
	// 取消拖死；各等待方按自己的 ctx 退出（oekit concurrency v0.6.0，x/sync 退役）。
	ch := p.dialGroup.DoChan(ctx, cfg.Name, func(dialCtx context.Context) (client.MCPClient, error) {
		return p.dialAndRegister(dialCtx, cfg)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		if res.Val == nil {
			return nil, fmt.Errorf("mcp: %s 建连结果为空", cfg.Name)
		}
		return res.Val, nil
	}
}

// dialAndRegister 建连 + Initialize + 入池（仅经 singleflight 调用）。
// 锁序纪律：p.mu 与 st.mu 互不嵌套——取状态/判 closed 在 p.mu 内完成即释放，
// 再动 st；写完连接后二次核对 closed，防止与 Close 交错泄漏。
func (p *Pool) dialAndRegister(ctx context.Context, cfg ServerConfig) (client.MCPClient, error) {
	st, err := p.connForDial(cfg.Name)
	if err != nil {
		return nil, err
	}
	if cli := st.cachedClient(); cli != nil {
		return cli, nil
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// 连接生命周期（transport 存活期 ctx + 双向 handler 注册）用池级 baseCtx；
	// cctx 只作 Initialize 的拨号预算（dialAndRegister 返回即 cancel）。
	// cli.Start 注册 server→client 请求/通知 handler（elicitation 等带外通道；
	// 不调 Start 则 handler 恒 nil，带外请求一律 METHOD_NOT_FOUND）——对已
	// Start 的 transport 幂等，仅补挂 handler（第八轮审计）。
	cli, tr, err := p.dial(p.baseCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s 建连失败: %w", cfg.Name, err)
	}
	if starter, ok := cli.(interface{ Start(context.Context) error }); ok {
		if serr := starter.Start(p.baseCtx); serr != nil {
			_ = cli.Close()
			return nil, fmt.Errorf("mcp: %s client 启动失败: %w", cfg.Name, serr)
		}
	}
	cli, protoVersion, err := initializeClient(cctx, cli, cfg.ClientInfo, p.ElicitationHandler)
	if err != nil {
		return nil, fmt.Errorf("mcp: %s %w", cfg.Name, err)
	}

	if p.RequestMeta != nil {
		// _meta 请求上下文注入（meta.go）：装饰器在 client() 单点包装——初次建连
		// 与自愈 redial 同走此路，evict 指针比对基于装饰器一致。
		cli = &metaClient{MCPClient: cli, metaFn: p.RequestMeta}
	}
	return p.registerConn(cfg.Name, st, cli, tr, protoVersion)
}

// connForDial 取/建 server 状态（建连前）；池已关闭报错。
func (p *Pool) connForDial(name string) (*connState, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, ErrPoolClosed
	}
	return p.connLocked(name), nil
}

// cachedClient 双检缓存命中（singleflight 复用方可能已等到别人建好连接）。
func (st *connState) cachedClient() client.MCPClient {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.cli == nil {
		return nil
	}
	st.lastUsed = time.Now()
	return st.cli
}

// initializeClient MCP 协议要求先 Initialize 才可调用；返回代际标记
// （Initialize 后才可知，现代协议 Ping 是 no-op，探活路径须分流）。
// 失败时关闭连接——调用方拿到 error 即连接已回收。
// 客户端身份：cfg.ClientInfo 优先（宿主自带身份，#150），缺省 mcpkit@Version
// （发版 ldflags 注入；server 侧按 ClientInfo 归因连接方，恒定/伪名会让升版
// 在 server 侧不可见）。
// 返回协商协议版本（raw 目录通道的现代协议判据；断言失败（测试桩）=空串=旧协议路径）。
func initializeClient(ctx context.Context, cli client.MCPClient, clientInfo *mcp.Implementation, elicitation client.ElicitationHandler) (client.MCPClient, string, error) {
	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	if clientInfo != nil {
		initReq.Params.ClientInfo = *clientInfo
	} else {
		initReq.Params.ClientInfo = mcp.Implementation{Name: "mcpkit", Version: Version}
	}
	if elicitation != nil {
		// 能力声明与 handler 同装（不声明则支持 elicitation 的 server 不会发起）
		initReq.Params.Capabilities.Elicitation = &mcp.ElicitationCapability{}
	}
	if _, err := cli.Initialize(ctx, initReq); err != nil {
		_ = cli.Close()
		return nil, "", fmt.Errorf("mcp: initialize 握手失败: %w", err)
	}
	protoVersion := ""
	// 包装前 concrete 类型仍可断言（lease.go PingServer 分流依据）
	if cc, ok := cli.(*client.Client); ok {
		protoVersion = cc.ProtocolVersion()
	}
	return cli, protoVersion, nil
}

// registerConn 连接入池：双检占位 + 与 Close 交错的两次 closed 核对
// （写入后池已关则摘掉回收，防泄漏）。已存在连接时关掉传入的这条。
func (p *Pool) registerConn(name string, st *connState, cli client.MCPClient, tr transport.Interface, protoVersion string) (client.MCPClient, error) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		_ = cli.Close()
		return nil, ErrPoolClosed
	}

	st.mu.Lock()
	if st.cli != nil {
		existing := st.cli
		st.mu.Unlock()
		_ = cli.Close()
		return existing, nil
	}
	// 连接换了目录必须重列（oagentkit/mcpkit#146 防御层）：detachLocked 已随连接
	// 清目录，但 catalogFor 的并发写入可能在 detach 后、本注册前落进来（列举
	// 所用连接已死）——残留目录会以旧工具面/schema 服务新连接，热换装变化
	// 静默不可见。注册即清零，目录生命周期严格随连接代际。
	st.catalog = nil
	st.cli = cli
	st.tr = tr
	st.lastUsed = time.Now()
	st.modern = mcp.IsModernProtocol(protoVersion)
	st.protoVersion = protoVersion
	st.mu.Unlock()

	// 与 Close 交错兜底：写入后若池已关，摘掉并回收，防泄漏
	p.mu.Lock()
	closed = p.closed
	p.mu.Unlock()
	if closed {
		p.evict(name, cli)
		return nil, ErrPoolClosed
	}
	return cli, nil
}

// evict 连接失效时从缓存摘除并关闭（仅当缓存中的仍是该连接），下次调用走重建；
// 同 server 目录缓存一并失效（重建连接后重新列举）。
func (p *Pool) evict(name string, cli client.MCPClient) {
	st := p.conn(name)
	if st == nil {
		_ = cli.Close()
		return
	}
	st.mu.Lock()
	if st.cli == cli {
		dead := st.detachLocked()
		st.mu.Unlock()
		_ = dead.Close()
		return
	}
	st.mu.Unlock()
	// 缓存里已是别的连接（并发自愈刚换上）：只关传入的这条，不动新连接
	_ = cli.Close()
}

// detachLocked 摘除连接并连带失效目录/代际（evict/ReapIdle/Close 三处同构的
// 失效逻辑单源；调用方须持 st.mu）。返回被摘下的连接供锁外 Close。
// tr/protoVersion 一并清空（oagentkit/mcpkit#61）：句柄与连接同生命周期——
// 残留旧值会让 evict 后、重新 registerConn 前的 catalogFor 快照到已死 transport
// （必然失败的列举 + 多一次 evict 抖动）；清空后该窗口回落类型化通道语义。
func (st *connState) detachLocked() client.MCPClient {
	cli := st.cli
	st.cli = nil
	st.catalog = nil
	st.modern = false
	st.tr = nil
	st.protoVersion = ""
	return cli
}

// dial 按配置构造 MCP client（stdio 或 streamable http）。
// transport 直构 + client.NewClient 装配（mcp-go v1.1 起 client 级选项——elicitation
// 等——只能在 NewClient 时挂，便捷构造器不接收）；stdio 便捷构造器自动 Start 的行为
// 在此显式化（直构不 Start 子进程不会拉起）。
func (p *Pool) dial(ctx context.Context, cfg ServerConfig) (client.MCPClient, transport.Interface, error) {
	if p.dialFn != nil { // 白盒测试注入口（生产恒 nil）
		return p.dialFn(ctx, cfg)
	}
	clientOpts := func() []client.ClientOption {
		if p.ElicitationHandler == nil {
			return nil
		}
		return []client.ClientOption{client.WithElicitationHandler(p.ElicitationHandler)}
	}
	switch {
	case len(cfg.Command) > 0:
		return dialStdio(ctx, cfg, clientOpts()...)
	case cfg.URL != "":
		return p.dialHTTP(ctx, cfg, clientOpts()...)
	default:
		return nil, nil, fmt.Errorf("mcp: server %s stdio（command）与 http（url）均未配置", cfg.Name)
	}
}

// dialStdio stdio 传输建连：argv[0] 只允许可执行名（防 argument injection），
// 环境只给白名单（procx.ChildEnv，绝不继承全量 os.Environ()）。
func dialStdio(ctx context.Context, cfg ServerConfig, clientOpts ...client.ClientOption) (client.MCPClient, transport.Interface, error) {
	if cfg.Command[0] == "" || strings.HasPrefix(cfg.Command[0], "-") {
		return nil, nil, fmt.Errorf("mcp: server %s 非法 command %q", cfg.Name, cfg.Command[0])
	}
	// 经 CommandFunc 接管 exec.Cmd：环境白名单纪律单一事实源。
	// 子进程生命周期必须与 dial ctx 解绑（WithoutCancel）：dial ctx 是连接级短预算
	// （Timeout，默认 30s），client() 返回即 cancel——绑上去会让 stdio server 在
	// 建连成功瞬间被杀，下次 tools/list 报 transport closed（v0.10.33 修复）。
	// 子进程由连接关闭路径收口（evict/闲置回收/Pool.Close → cli.Close）。
	t := transport.NewStdioWithOptions(cfg.Command[0], cfg.Env, cfg.Command[1:],
		transport.WithCommandFunc(func(ctx context.Context, command string, env []string, args []string) (*exec.Cmd, error) {
			cmd := exec.CommandContext(context.WithoutCancel(ctx), command, args...)
			cmd.Env = pkgprocx.ChildEnv(env)
			cmd.Dir = cfg.Dir
			return cmd, nil
		}))
	if err := t.Start(ctx); err != nil {
		return nil, nil, fmt.Errorf("mcp: server %s stdio 启动失败: %w", cfg.Name, err)
	}
	// 单源 request-ID 包装（oagentkit/mcpkit#65）：typed client 与 raw 目录通道
	// 共用本 transport，wire ID 必须同源分配——登记的句柄即包装器（catalogFor
	// 的 raw 通道经它取号）。能力面按 inner 动态暴露（stdio 不冒充 HTTPConnection；
	// oagentkit/mcpkit#233）。
	shared := wrapSharedID(t)
	return client.NewClient(shared, clientOpts...), shared, nil
}

// isNilTokenStore 报告 OAuth TokenStore 是否为 nil 或 typed-nil（接口非 nil、
// 持有 nil 指针）：只判 == nil 会放行 typed-nil，随后 transport 取 token 时
// 在 nil 接收者上解引用 panic。
func isNilTokenStore(s client.TokenStore) bool {
	if s == nil {
		return true
	}
	rv := reflect.ValueOf(s)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface, reflect.Func:
		return rv.IsNil()
	}
	return false
}

// dialHTTP streamable http 传输建连（可挂 OAuth）。
func (p *Pool) dialHTTP(ctx context.Context, cfg ServerConfig, clientOpts ...client.ClientOption) (client.MCPClient, transport.Interface, error) {
	cfg = p.expandServerEnv(cfg) // ${VAR} dial 期展开（见 expandServerEnv）
	httpOpts := []transport.StreamableHTTPCOption{
		transport.WithHTTPHeaders(cfg.Headers),
		// 每请求兜底（含 tools/call）：与建连预算 Timeout 分离——误用连接级
		// 30s 会让长工具调用在 HTTP 传输下永远失败
		transport.WithHTTPTimeout(cfg.requestTimeoutOr(DefaultRequestTimeout)),
	}
	if cfg.OAuth != nil {
		if isNilTokenStore(cfg.OAuth.TokenStore) {
			return nil, nil, fmt.Errorf("mcp: server %s OAuth 配置缺 TokenStore（nil/typed-nil；缺省内存 store 会在重连后丢授权态）", cfg.Name)
		}
		// OAuth 客户端（批次五十六 C）：静态 headers 保留（可与 Bearer 共存——
		// 代理网关类附加头），token 注入由 transport 内 oauthHandler 承担（PKCE 恒开）。
		httpOpts = append(httpOpts, transport.WithHTTPOAuth(client.OAuthConfig{
			ClientID:              cfg.OAuth.ClientID,
			ClientSecret:          cfg.OAuth.ClientSecret,
			RedirectURI:           cfg.OAuth.RedirectURI,
			Scopes:                cfg.OAuth.Scopes,
			TokenStore:            cfg.OAuth.TokenStore,
			AuthServerMetadataURL: cfg.OAuth.MetadataURL,
			PKCEEnabled:           true,
		}))
	}
	tt, err := transport.NewStreamableHTTP(cfg.URL, httpOpts...)
	if err != nil {
		return nil, nil, fmt.Errorf("mcp: server %s http transport 构造失败: %w", cfg.Name, err)
	}
	// 单源 request-ID 包装（同 dialStdio）：typed/raw 双通道 wire ID 同源；
	// HTTPConnection 能力面按 inner 动态暴露（版本头协商照常转发）。
	shared := wrapSharedID(tt)
	return client.NewClient(shared, clientOpts...), shared, nil
}

// firstPositive 非零胜出（Timeout/RequestTimeout/ProbeTimeout 三处回退单源）。
func firstPositive(vals ...time.Duration) time.Duration {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}

// timeoutOr cfg.Timeout 的非零回退。
func (c ServerConfig) timeoutOr(d time.Duration) time.Duration {
	return firstPositive(c.Timeout, d)
}

// DefaultRequestTimeout HTTP 传输单请求兜底缺省。
const DefaultRequestTimeout = 10 * time.Minute

// DefaultCallTimeout stdio 工具调用兜底缺省（与 DefaultRequestTimeout 同值）。
const DefaultCallTimeout = 10 * time.Minute

func (c ServerConfig) requestTimeoutOr(d time.Duration) time.Duration {
	return firstPositive(c.RequestTimeout, d)
}

// stdioCallTimeout 该 server 的工具调用兜底预算：
//   - stdio（Command 非空）：CallTimeout（≤ 0 取缺省 DefaultCallTimeout）——
//     「不设限」就是那个挂死形态（调用永不返回 + 连接因在途登记永不回收）；
//   - HTTP：0（不设）——兜底归传输层的 RequestTimeout，本层不叠加
//     （HTTP 路径行为不变）。
func (c ServerConfig) stdioCallTimeout() time.Duration {
	if len(c.Command) == 0 {
		return 0
	}
	if c.CallTimeout > 0 {
		return c.CallTimeout
	}
	return DefaultCallTimeout
}

// Close 关闭全部缓存连接并拒绝后续建连（幂等）；停止闲置回收协程。Close 后池不可复用。
// 返回值聚合各连接的关闭错误（errors.Join，前缀 server 名）——「有连接没收干净」
// 从 OnError 侧的隐式信号升级为返回值；全部干净返回 nil。ctx 是生命周期契约
// 参数：Close 是立即路径（在飞调用撞传输错误，不做等待——要优雅收尾走 Drain），
// ctx 当前不阻塞任何步骤，为宿主收口钩子（bootstrap AddResource 同型）直连而设。
// 锁序：先在 p.mu 内标记 closed 并摘出各 connState 指针，释放后再逐个收连接——
// 绝不在持 p.mu 时抢 st.mu（与 dialAndRegister 的写入路径交叉会死锁）。
func (p *Pool) Close(ctx context.Context) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	states := make([]namedConn, 0, len(p.conns))
	for name, st := range p.conns {
		states = append(states, namedConn{name: name, st: st})
	}
	p.reaping = false
	cancel := p.baseCancel
	p.mu.Unlock()
	return p.teardown(cancel, states)
}

// namedConn 断连收口的配对载体：connState 从 p.conns 摘出后不再携带名字，
// 关闭错误聚合需要它指认「谁没关干净」。
type namedConn struct {
	name string
	st   *connState
}

// teardown 断连收口（Close/Drain 共用；closed 已置位且状态已摘出，锁外执行）：
// baseCtx 取消（连接生命周期 ctx + 带外请求通道终结）+ 逐 server 摘连接并
// Close，聚合非 nil 的关闭错误返回。
func (p *Pool) teardown(cancel context.CancelFunc, states []namedConn) error {
	if cancel != nil {
		cancel() // 连接生命周期 ctx 收口（带外请求通道随连接关闭一并终结）
	}
	var closeErrs []error
	for _, nc := range states {
		nc.st.mu.Lock()
		cli := nc.st.detachLocked()
		nc.st.mu.Unlock()
		if cli != nil {
			if err := cli.Close(); err != nil {
				closeErrs = append(closeErrs, fmt.Errorf("close mcp server %s: %w", nc.name, err))
			}
		}
	}
	return errors.Join(closeErrs...)
}

// CloseServer 关闭指定 server 的缓存连接并连带失效其目录缓存（幂等；无该
// server 或无连接时静默返回 nil）。被关闭的 server 下次调用透明重建（lazy
// 建连，与 evict/闲置回收同形）。
//
// 这是治理热换装（包声明/池/配置热替换）时对旧连接的**确定性断连路径**
// （oagentkit/mcpkit#63）：此前 mcpkit 无按 server 的断连 API，热换装后旧
// MCP 连接只能漏着等闲置回收——回收时机依赖对端空闲行为，不受本方控制，
// server 侧连接/租约资源在热治理路径上确定性泄漏。
//
// 与 ReapIdle 的分工：同构的 detach+Close，但 ReapIdle 是池自主决策（经
// OnError 侧面观测），本方法是调用方显式发起（调用方自己知道关了谁，不发
// OnError 免观测噪音）。
//
// 在途调用**不等待**：旧连接上的在途调用将收到传输层错误并由自愈层透明
// 重建（拒绝服务的是连接，不是调用）。要「等在飞收尾再断」的停机语义走 Drain。
func (p *Pool) CloseServer(ctx context.Context, name string) error {
	st := p.conn(name)
	if st == nil {
		return nil
	}
	st.mu.Lock()
	cli := st.detachLocked()
	st.mu.Unlock()
	if cli != nil {
		if err := cli.Close(); err != nil {
			return fmt.Errorf("close mcp server %s: %w", name, err)
		}
	}
	return nil
}

// ErrPoolClosed 池已关闭（Close/Drain 收口后）的终态拒绝哨兵。
// 收口后新取连/建连登记/目录列举/装配的六个拒绝出口统一返回本哨兵（或经 %w
// 包裹）：调用方按包契约用 errors.Is(err, ErrPoolClosed) 判定终态（该重建池、
// 不应重试），而不是靠文案匹配。文本保持「mcp: 池已关闭」兼容既有文案匹配方。
var ErrPoolClosed = errors.New("mcp: 池已关闭")

// ErrDrainIncomplete Drain 的排空窗口（ctx）期满仍有在飞调用——已带硬断返回，
// 这笔调用会收到传输层错误。errors.Is 判定；不计入连接关闭错误（那是
// teardown 返回值的一部分）。
var ErrDrainIncomplete = errors.New("mcp: 排空窗口期满仍有在飞调用，已硬断")

// Drain 停机收口（oagentkit/mcpkit#63）：**拒绝新取连 → 等在飞调用收尾 →
// 断全部连接**。三步语义写死：
//
//  1. 立即置 closed——此后 Tools/client 一律报「池已关闭」，新连接/新目录
//     装配/自愈 redial 全部 fail-fast（在飞调用不受此步影响，继续收尾）；
//  2. 等待全部 server 的在途调用（leaseUse 登记）归零，排空窗口由 ctx 编码
//     （context.WithTimeout）：ctx 可取消（含 deadline）时等到在飞归零或
//     窗口结束；context.Background() 即不等待立即硬断（旧 timeout<=0 形态）。
//     期满则带着仍在飞的调用硬断并返回包裹 [ErrDrainIncomplete] 的
//     error——停机收口不得被单笔长调用无限阻塞；
//  3. 断全部连接并停闲置回收（与 Close 同构收口：conns 摘除 + baseCtx 取消
//     + 回收循环停止），聚合连接关闭错误返回。幂等：重复 Drain/Close 无副作用。
//
// 与 Close 的区别：Close 立即断连（在飞调用撞传输错误、由自愈重连——但池
// 已关，重连失败）；Drain 给在飞调用一个优雅收尾窗口。热换装旧池时若调用
// 方仍持有旧池装配的工具引用，用 Drain 让在飞调用自然完成后再断；若确定
// 无在飞（或可容忍失败重试到新池），直接 Close 即可。
func (p *Pool) Drain(ctx context.Context) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil // 已收口（幂等；早先的 Drain/Close 已覆盖断连与停轮）
	}
	p.closed = true
	states := make([]namedConn, 0, len(p.conns))
	for name, st := range p.conns {
		states = append(states, namedConn{name: name, st: st})
	}
	p.reaping = false
	cancel := p.baseCancel
	p.mu.Unlock()

	var drainIncomplete bool
	if _, hasDeadline := ctx.Deadline(); hasDeadline || ctx.Done() != nil {
		for {
			busy := false
			for _, nc := range states {
				nc.st.mu.Lock()
				n := nc.st.inFlight
				nc.st.mu.Unlock()
				if n > 0 {
					busy = true
					break
				}
			}
			if !busy {
				break
			}
			select {
			case <-ctx.Done():
				drainIncomplete = busy
			case <-time.After(2 * time.Millisecond): // 轮询粒度：停机路径，不追求事件驱动
				continue
			}
			break
		}
	}
	err := p.teardown(cancel, states)
	if drainIncomplete {
		return errors.Join(ErrDrainIncomplete, err)
	}
	return err
}

// expandServerEnv dial 期展开 ${VAR}（第十轮落地）：Headers 全量 + OAuth
// 凭据类字符串。「token 不落配置文件」纪律此前纯靠调用方自觉先展开（零接线），
// 现在焊在池边界。展开结果只进本次 dial 副本、绝不回写 p.cfgs——redial 从
// 原始声明重新展开（环境轮转后新值生效；展开产物不含 ${ 标记，幂等）。
// 缺失变量保留字面量（ExpandEnvRef 既有语义）并经 OnError 聚合上报。
func (p *Pool) expandServerEnv(cfg ServerConfig) ServerConfig {
	missing := map[string]struct{}{}
	collect := func(name string) { missing[name] = struct{}{} }
	cfg.Headers = ExpandEnvRefs(cfg.Headers, collect)
	if cfg.OAuth != nil {
		o := *cfg.OAuth
		o.ClientID = ExpandEnvRef(o.ClientID, collect)
		o.ClientSecret = ExpandEnvRef(o.ClientSecret, collect)
		o.MetadataURL = ExpandEnvRef(o.MetadataURL, collect)
		o.RedirectURI = ExpandEnvRef(o.RedirectURI, collect)
		cfg.OAuth = &o
	}
	if len(missing) > 0 {
		p.notifyError(cfg.Name, fmt.Errorf("mcp: server %s 环境引用未定义（字面量保留上线）: %v",
			cfg.Name, sortedEnvNames(missing)))
	}
	return cfg
}
