// 目录层（批次对标 ZCode「连接时一次 tools/list、注册面全量」adapters/src/mcp）：
// 每条连接建立后仅首次取目录走一次线上 ListTools，此后 Tools() 命中内存缓存；
// 连接被 evict（列举失败/探活死亡/自愈摘除）时目录随连接一并失效，重建连接后
// 重新列举。第三方 server 工具面在连接生命周期内视为静态——工具集变化需重连
// 生效，换来每次专家装配/直调不再全量走线（此前 einomcp.GetTools 每次 Tools()
// 都发一轮 ListTools）。
//
// 注解（annotations）随目录同源提取，供并发治理与风险分级消费（对标 ZCode
// readOnlyHint/idempotentHint/destructiveHint → 风险级 + concurrentSafe 映射）。
//
// 生命周期: Experimental——未过一个 minor 无 breaking 窗口（api-compat.md 晋级条件一），初值不承诺兼容
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/oagentkit/mcpkit/iface"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/eino-contrib/jsonschema"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
)

// ToolHints 工具注解归一（mcp.ToolAnnotation 子集，nil 视为规范缺省）。
type ToolHints struct {
	ReadOnly    bool
	Idempotent  bool
	Destructive bool
}

// ConcurrentSafe 读读可并行（readOnly+idempotent，对标 ZCode concurrentSafe）；
// 缺省注解按非安全处理——保守。
func (h ToolHints) ConcurrentSafe() bool { return h.ReadOnly && h.Idempotent }

// RiskLevel 风险级（对标 ZCode：readOnly→low、destructive→high、其余 medium）。
func (h ToolHints) RiskLevel() string {
	switch {
	case h.ReadOnly:
		return "low"
	case h.Destructive:
		return "high"
	default:
		return "medium"
	}
}

// hintsOf mcp.Tool 注解 → 归一 hints。DestructiveHint 缺省语义按 MCP 规范为 true
// （除非声明只读）；mcp-go 服务端 NewTool 本身也缺省填 false/true。
func hintsOf(t mcp.Tool) ToolHints {
	a := t.Annotations
	var h ToolHints
	if a.ReadOnlyHint != nil {
		h.ReadOnly = *a.ReadOnlyHint
	}
	if a.IdempotentHint != nil {
		h.Idempotent = *a.IdempotentHint
	}
	switch {
	case a.DestructiveHint != nil:
		h.Destructive = *a.DestructiveHint
	case !h.ReadOnly:
		h.Destructive = true
	}
	return h
}

// toolEntry 目录条目：原始工具定义 + 归一注解 + schema 原文（raw 通道时有值；
// rawInput 优先于 tool.InputSchema——原始通道保 wire 原文，类型化只是有限投影）。
type toolEntry struct {
	tool         mcp.Tool
	rawInput     json.RawMessage
	outputSchema json.RawMessage
	hints        ToolHints
}

// listTools 线上列举**全量目录**（两条通道均按 nextCursor 翻完全部页，
// mcpkit#223：分页型 server 此前只取第一页即静默截断）。tr 非 nil（生产建连
// 登记的 transport 句柄）走原始通道，schema 双无损；nil（测试注入 client 等）
// 回落类型化通道（mcp-go Client.ListTools 已跟随 nextCursor），outputSchema
// 置空——类型化只是有限投影，宁缺勿假（消费方按「未声明」处理）。
func listTools(ctx context.Context, cli client.MCPClient, tr transport.Interface, protoVersion string, timeout time.Duration) ([]toolEntry, error) {
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if tr != nil {
		raw, rerr := fetchRawToolsList(cctx, tr, protoVersion)
		if rerr != nil {
			return nil, rerr
		}
		return parseRawToolsList(raw)
	}
	res, err := cli.ListTools(cctx, mcp.ListToolsRequest{})
	if err != nil {
		return nil, err
	}
	entries := make([]toolEntry, 0, len(res.Tools))
	for _, t := range res.Tools {
		entries = append(entries, toolEntry{tool: t, hints: hintsOf(t)})
	}
	return entries, nil
}

// convTools 目录条目 → eino 工具（内存转换，无 IO）。
//
// allow 语义（**破坏式变更**，v0.9.0）：
//   - allow 为空 ⇒ **不授予任何工具**（缺省拒绝）；
//   - all 为真（ToolSpec.AllowAll 或 allow 含 "*"）⇒ 该 server 全部工具；
//   - 其余 ⇒ 按工具名白名单。过滤保持服务端目录序（与 eino-ext GetTools 行为一致）。
//
// 白名单可写**原始工具名**（server 内）或**带 server 的全名**（"server.tool"）——
// 两种写法都命中（下游配置里两种都常见；跨 server 同名时只有全名是确定的）。
//
// 入参 schema 转换失败 ⇒ 整批返回 error（oagentkit/mcpkit#134，对齐 eino-ext
// v0.0.9 GetTools 的硬失败口径）：坏 schema 不得让该 server 的工具面带着
// 「接受任意参数」的假契约悄悄上模型——失败由调用方汇入 Pool.Tools 的 Failed
// 面并经 OnError 发射，而不是静默出一批零约束工具。
func convTools(cli client.MCPClient, entries []toolEntry, allow []string, all bool, server string, textResult bool) ([]tool.BaseTool, error) {
	want := map[string]struct{}{}
	for _, n := range allow {
		if n == allowAllWildcard {
			continue
		}
		want[n] = struct{}{}
	}
	out := make([]tool.BaseTool, 0, len(entries))
	for _, e := range entries {
		if !all && !toolAllowed(e, want, server) {
			continue
		}
		t, err := convTool(cli, e, server, textResult)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// toolAllowed 该目录条目是否命中白名单（原始名或带 server 的全名）。
func toolAllowed(e toolEntry, want map[string]struct{}, server string) bool {
	if _, ok := want[e.tool.Name]; ok {
		return true
	}
	_, ok := want[qualifiedName(server, e.tool.Name)]
	return ok
}

// qualifiedName 工具的**暴露名**：server + "." + 原始名。
//
// 为什么暴露名要带 server（issue #29）：同一个工具名可以来自不同 server——
// 不带命名空间时，给模型的工具清单里会出现两组同名工具，模型无法从名字分辨
// 来源，命中哪个取决于装配顺序。
//
// ⚠️ 暴露名只是**给模型看的**：调用 server 时仍用原始名（见 invokableTool.wireName）——
// server 那边登记的是原始名，发带命名空间的名字过去会被拒。
func qualifiedName(server, name string) string {
	if server == "" {
		return name
	}
	return server + "." + name
}

// convTool 单条目录 → eino 可调用工具。转换口径与 eino-ext components/tool/mcp
// v0.0.9 GetTools 一致：InputSchema → JSON Schema → ParamsOneOf——**转换失败
// 返回 error**（同 eino-ext 的硬失败；mcpkit#134：此前吞错把零值 schema 序列化成
// JSON Schema `true`，模型面拿到「接受任意实例」的假契约）。isError:true 的
// 降级由上层 WrapErrorAsObservation 承担——其识别锚点是错误文本
// "mcp server return error"，勿改动该文案（类型化 toolResultError 的 Error()
// 仍输出此文案；改文案须同步 observe 兜底与测试锚点）。
func convTool(cli client.MCPClient, e toolEntry, server string, textResult bool) (tool.BaseTool, error) {
	return newInvokableTool(cli, e, qualifiedName(server, e.tool.Name), nil, textResult)
}

// newInvokableTool 装配可调用工具；exposed 为暴露给模型的工具名（带 server 命名空间）；
// lease 非 nil 时调用期登记在途（闲置回收跳过）；textResult 语义见 Pool.TextResult。
//
// 入参 schema 的 Marshal/Unmarshal 失败显式返回 error（oagentkit/mcpkit#134，
// AGENTS.md「所有 error 禁止 _ 忽略」）：此前两处 `_ =` 吞错 ⇒ inputSchema 保持
// 零值 ⇒ 序列化成 JSON Schema 布尔 `true`（接受任意实例）——server 侧声明的
// 必填参数约束在 client 侧整个消失，且列举零报错。eino-ext 同一处是硬失败。
func newInvokableTool(cli client.MCPClient, e toolEntry, exposed string, lease func() func(), textResult bool) (tool.BaseTool, error) {
	inputSchema := &jsonschema.Schema{}
	inputRaw := e.rawInput
	if len(inputRaw) == 0 {
		var merr error
		inputRaw, merr = json.Marshal(e.tool.InputSchema)
		if merr != nil {
			return nil, fmt.Errorf("mcp: 工具 %s 入参 schema 序列化失败: %w", e.tool.Name, merr)
		}
	}
	if uerr := json.Unmarshal(inputRaw, inputSchema); uerr != nil {
		return nil, fmt.Errorf("mcp: 工具 %s 入参 schema 解析失败: %w", e.tool.Name, uerr)
	}
	return &invokableTool{
		cli:          cli,
		lease:        lease,
		outputSchema: e.outputSchema,
		textResult:   textResult,
		// wireName：调用 server 时用的**原始**工具名（server 那边登记的是它）。
		// 暴露名带 server 命名空间，那是给模型看的——发过去 server 不认。
		wireName: e.tool.Name,
		info: &schema.ToolInfo{
			Name:        exposed,
			Desc:        e.tool.Description,
			ParamsOneOf: schema.NewParamsOneOfByJSONSchema(inputSchema),
		},
	}, nil
}

// invokableTool eino 可调用工具（eino-ext toolHelper 的等价自持版；调用请求构造
// 与结果序列化口径保持一致）。
type invokableTool struct {
	cli  client.MCPClient
	info *schema.ToolInfo
	// wireName 调用 server 时用的**原始**工具名（server 那边登记的是它）。
	// 与 info.Name（暴露名，带 server 命名空间）分开：暴露名是给模型看的，
	// 线上必须是原始名，否则 server 认不出这个工具。
	wireName string
	// lease 调用期在途登记（Pool.leaseUse）；nil = 不登记（测试桩）。
	lease func() func()
	// outputSchema 工具声明的出参 schema（raw 通道无损；typed 回退为空）。
	outputSchema json.RawMessage
	// textResult 语义见 Pool.TextResult。
	textResult bool
	// callTimeout 工具调用的单请求兜底预算（0 = 不设；stdio 由
	// ServerConfig.CallTimeout 装配，HTTP 侧归传输层 RequestTimeout——
	// oagentkit/mcpkit#186）。
	callTimeout time.Duration
}

// callCtx 工具调用的兜底预算 ctx：stdio 挂死的 server（进程活着但不应答）
// 会让 tools/call 永久阻塞——调用永不返回，且在途登记持续挂着 ⇒ 闲置回收
// 永远跳过该连接（既不被回收也无任何可观测信号）。预算到期 ⇒ 调用返回错误、
// 租约释放（end），连接可被回收。
//
// 预算 ≤ 0 = 不设（HTTP 路径：兜底归传输层 RequestTimeout）。
func (m *invokableTool) callCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	if m.callTimeout <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, m.callTimeout)
}

// callName 取调用 server 时用的原始工具名；未设置时回落暴露名
// （直接构造本类型的测试桩没有 wireName）。
func (m *invokableTool) callName() string {
	if m.wireName == "" {
		return m.info.Name
	}
	return m.wireName
}

// RawNamer 原始工具名能力接口：单源在 iface（协议中立，下游零 mcp-go 消费），
// 本包别名透传；语义文档见 iface.RawNamer。
type RawNamer = iface.RawNamer

func (m *invokableTool) RawToolName() string { return m.callName() }

// mcpClient 暴露本工具绑定的底层连接（mcpClienter 能力面）：自愈链经
// selfHealTool.currentClient 解析「当前 inner 实际持有的连接」做 evict 实例
// 比对（oagentkit/mcpkit#88）——换代即随新工具走，比对基准不再凝固装配代。
func (m *invokableTool) mcpClient() client.MCPClient { return m.cli }

// RawToolNameOf 取工具的原始名：实现 RawNamer 的（本包装配的）直取；否则
// 回落 Info().Name（测试桩/外部实现——此时暴露名即所能给出的最好值）。
func RawToolNameOf(t tool.BaseTool) string {
	if rn, ok := t.(RawNamer); ok {
		return rn.RawToolName()
	}
	if info, err := t.Info(context.Background()); err == nil && info != nil {
		return info.Name
	}
	return ""
}

// OutputSchema 可选能力接口（schema.go OutputSchemer）。
func (m *invokableTool) OutputSchema() json.RawMessage { return m.outputSchema }

func (m *invokableTool) Info(context.Context) (*schema.ToolInfo, error) { return m.info, nil }

// InvokableRun 执行一次工具调用。返回口径**双档**（oagentkit/mcpkit#39）：
//
//   - 缺省（Pool.TextResult=false）：返回**完整 CallToolResult JSON 信封**
//     ——与 eino-ext toolHelper 同口径（eino 生态默认由宿主剥壳；本包提供
//     UnwrapMCPText 单源剥壳器，observe 层的 ToolResultError payload 也按
//     信封形态消费）。
//   - Pool.TextResult=true：返回剥壳后的**文本内容**（UnwrapMCPText：
//     content[].text 优先，缺失回落 structuredContent，image/audio 等无文本
//     payload 给紧凑占位）——宿主按 tool.Tool 惯例把返回值直接喂给 LLM/前端
//     的多数场景用这一档，不必自行维护剥壳配对。
//
// isError:true 的业务失败两档同型：ToolResultError 上抛（payload 恒为信封
// JSON，observe 层依赖该形态剥错误文本，勿改）。
func (m *invokableTool) InvokableRun(ctx context.Context, args string, _ ...tool.Option) (string, error) {
	if m.lease != nil {
		end := m.lease()
		defer end()
	}
	if args == "" {
		args = "{}"
	}
	// 本地入参校验（oagentkit/mcpkit#213）：非法 JSON 在客户端即可确诊为参数错
	// （KindInvalidArgs「改调用方」），请求不出进程；此前交给 mcp-go marshal
	// 失败后被归 KindUnknown，且文案只提 json.Marshal 不提入参。
	if !json.Valid([]byte(args)) {
		var raw json.RawMessage
		uerr := json.Unmarshal([]byte(args), &raw)
		return "", &ClassifiedError{
			Kind: KindInvalidArgs,
			Err: fmt.Errorf("mcp: 工具 %s 的 args 入参不是合法 JSON（调用方传参错误，长度 %d 字节）: %w",
				m.callName(), len(args), uerr),
		}
	}
	// 调用兜底预算（oagentkit/mcpkit#186）：stdio 挂死时调用永不返回。
	cctx, cancel := m.callCtx(ctx)
	defer cancel()
	result, err := m.cli.CallTool(cctx, mcp.CallToolRequest{
		Request: mcp.Request{Method: "tools/call"},
		Params: mcp.CallToolParams{
			// 线上用**原始**工具名：暴露名带 server 命名空间，那是给模型看的，
			// server 那边登记的是原始名。
			Name:      m.callName(),
			Arguments: json.RawMessage(args),
		},
	})
	if err != nil {
		// 出口包定协议层分类（ClassifiedError 保链，errors.Is/As 穿透）：消费方
		// 零 mcp-go 地板（iface.KindOf 纯解包）的契约前提——协议层事实在出口
		// 落定，消费方不再触协议实现。
		return "", Classify(fmt.Errorf("failed to call mcp tool: %w", err))
	}
	marshaled, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal mcp tool result: %w", err)
	}
	if result.IsError {
		// 类型化业务失败（isError:true）：observe/errors.As 经 ToolResultError
		// 识别；Error() 文案保持锚点，兼容仅认文案的旧消费方。
		return "", &ToolResultError{payload: marshaled}
	}
	if m.textResult {
		return UnwrapMCPText(string(marshaled)), nil
	}
	return string(marshaled), nil
}

var (
	_ tool.BaseTool      = (*invokableTool)(nil)
	_ tool.InvokableTool = (*invokableTool)(nil)
	_ mcpClienter        = (*invokableTool)(nil)
)

// catalogFor 取 server 目录（缓存优先，缺则线上列举一次并落缓存）。列举失败 =
// 连接失效：摘除连接并回错（调用方经 OnError 观测、跳过该 server）。
// 并发列举重复发起无碍——落缓存时先到者为准，后来者让位。
//
// 代际绑定（oagentkit/mcpkit#146）：connState 跨重建复用（detachLocked 只清字段
// 不换对象），列表又不持 lease（inFlight==0，回收不被挡）——「列举成功」与
// 「落缓存」之间连接可被 evict/redial 换代。落缓存前比对 st.cli 与列举所用连接
// （与 evict 的实例比对同款）：换代即不写，旧连接的目录不得写到新连接上——否则
// 热换装的工具面变化静默不可见，probeFingerprint 的比对基准也被旧目录污染。
func (p *Pool) catalogFor(ctx context.Context, cfg ServerConfig, cli client.MCPClient) ([]toolEntry, error) {
	st := p.connLockedOrNil(cfg.Name)
	if st == nil {
		return nil, fmt.Errorf("mcp: 池已关闭")
	}
	st.mu.Lock()
	if st.catalog != nil {
		entries := st.catalog
		st.mu.Unlock()
		return entries, nil
	}
	// tr/protoVersion 快照在临界区内读（oagentkit/mcpkit#43，-race 实测）：
	// 与 registerConn 的写入构成 data race——G1 缓存未命中进 catalogFor、
	// G2 自愈 evict + 重新 dial 走 registerConn 写同字段，无锁读并发。
	tr, protoVersion := st.tr, st.protoVersion
	st.mu.Unlock()

	entries, err := listTools(ctx, cli, tr, protoVersion, cfg.timeoutOr(DefaultTimeout))
	if err != nil {
		if ctx.Err() != nil {
			// 调用方 ctx 取消 ≠ 连接死亡：健康连接不得摘除（与 dial 的
			// WithoutCancel、探活的本地取消甄别同纪律——第六轮审计）
			return nil, fmt.Errorf("mcp: %s 列举未完成（本地取消，连接保留）: %w", cfg.Name, err)
		}
		p.evict(cfg.Name, cli)
		return nil, fmt.Errorf("mcp: %s 列举工具失败: %w", cfg.Name, err)
	}
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return nil, fmt.Errorf("mcp: 池已关闭")
	}
	st.mu.Lock()
	switch {
	case st.catalog != nil:
		entries = st.catalog // 先到者已落缓存：后来者让位
	case st.cli == cli:
		st.catalog = entries // 仍是列举时那条连接：正常落缓存
	default:
		// 列举期间连接换代（evict/redial）：旧目录不入缓存，本次结果照常返回
		//（调用方装配的工具绑在它自己持有的连接上，传输层死亡由自愈接管）；
		// 新连接的目录由下一次 catalogFor 对着 st.cli 现值重列。
	}
	st.mu.Unlock()
	return entries, nil
}

// Hints 目录注解快照（server 名 → 工具名 → 注解）。server 未配置或未列举 → nil。
// 供装饰层做并发治理与风险分级；返回副本，调用方可自由持有。
func (p *Pool) Hints(server string) map[string]ToolHints {
	st := p.conn(server)
	if st == nil {
		return nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.catalog == nil {
		return nil
	}
	out := make(map[string]ToolHints, len(st.catalog))
	for _, e := range st.catalog {
		out[e.tool.Name] = e.hints
	}
	return out
}
