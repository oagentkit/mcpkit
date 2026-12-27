package mcp

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// SelfcheckOptions 自检参数。
type SelfcheckOptions struct {
	// Server server 名（结果标识；缓存键 = 名 + 声明面指纹，
	// 见 selfcheckCacheKey——mcpkit#109/#113）。
	Server string
	// Timeout **整轮自检**的超时预算（默认 10s）：initialize 握手 + ping +
	// 列举 + ProbeTools 的逐工具探针**共享**这一个预算（oagentkit/mcpkit#143）。
	// 工具数 × 单工具耗时超过它时，探针循环后半段标 ToolUnreachable（探针
	// 预算耗尽，状态未知——不是 ToolFailed：本地预算不够 ≠ 工具坏了）。
	// 给慢工具 server 跑 ProbeTools 请按需调大。
	Timeout time.Duration
	// TTL 目录缓存有效期（建议显式传 DefaultSelfcheckTTL=30s）。<= 0 表示
	// 不缓存（每次都实拉）——实现与本文档一致（oagentkit/mcpkit#45：此前
	// 0 被重映射成默认 30s，巡检方按文档传 0 拿到 Cached=true 陈旧结论）。
	// 不可达结论永不入缓存（恢复即时可见，oagentkit/mcpkit#44/#48）；
	// 可达但逐工具探针产出 ToolFailed 的结论同样不入缓存（oagentkit/mcpkit#211）。
	//
	// 为什么需要缓存：自检是「高频拉目录」的动作，而 MCP 侧的工具目录
	// 在连接生命周期内视为静态（见 catalog.go）。没有 TTL 时，每次探活
	// 都会打一轮 tools/list —— 部署机的巡检会把 server 压垮。
	TTL time.Duration
	// ProbeTools 是否逐工具做一次**调用**探测（默认 false）。
	//
	// true = 每个工具都真调一次（最彻底，但有副作用：会真的执行工具）。
	// 默认 false = 只探连通性 + 拉目录（无副作用）。
	// 工具「存在但调不通」这种情形，用 tools/call 探针单点确认（见 ProbeTool）。
	ProbeTools bool
	// ProbeArgs 逐工具探测时的参数（nil = 用空对象）。
	ProbeArgs map[string]any
	// Initialize 是否在自检前先发 initialize 握手。
	//
	// 默认 false：调用方通常传**已建连**的 client（Pool 的 client 都已
	// 握手过）。但若传的是裸 client（未 initialize），协议请求会返回
	// "client not initialized"——那时自检会误判成 server 不可达。
	// 自检是「诊断工具」，不该因为握手缺失而给出错误结论，
	// 所以提供这个开关。
	Initialize bool
	// Expected 声明期望的工具面（可选）。
	//
	// 给了它，自检会逐个核：这���工具在不在 server 目录里、在但调不通。
	// 这是「装包≠开洞」这类治理规则的输入——只有把声明面与实际面对照，
	// 才能发现「我以为有的工具其实没有」。
	Expected Catalog
}

// DefaultSelfcheckTimeout 自检默认超时。
const DefaultSelfcheckTimeout = 10 * time.Second

// DefaultSelfcheckTTL 自检默认目录缓存 TTL。
const DefaultSelfcheckTTL = 30 * time.Second

// ToolStatus 单个工具的自检状态。
type ToolStatus string

const (
	// ToolOK 工具在目录里且连通。
	ToolOK ToolStatus = "ok"
	// ToolMissing 工具在声明面里但 server 目录里没有（契约/配置问题）。
	ToolMissing ToolStatus = "missing"
	// ToolUnreachable server 连不上，工具状态未知（**不是** missing）。
	ToolUnreachable ToolStatus = "unreachable"
	// ToolFailed 工具存在但调用失败。
	ToolFailed ToolStatus = "failed"
)

// ToolCheck 单个工具的自检结果。
type ToolCheck struct {
	// Tool 工具名。
	Tool string
	// Status 状态。
	Status ToolStatus
	// Kind 失败时的错误分类（Status==ToolOK 时为 KindUnknown）。
	Kind ErrorKind
	// Reason 人类可读的失败原因（Status==ToolOK 时为空）。
	Reason string
	// Err 原始错误（供 errors.Is/As 穿透）。
	Err error
}

// SelfcheckResult 单个 server 的自检结果。
type SelfcheckResult struct {
	// Server server 名。
	Server string
	// Reachable 连通性（server 能否应答协议请求）。
	Reachable bool
	// Tools 逐工具结果（按工具名排序）。
	Tools []ToolCheck
	// Catalog server 实际提供的工具目录（连通时有效）。
	Catalog Catalog
	// Expected 声明期望的工具面（可选，供差集比对）。
	Expected Catalog
	// Diff 期望 vs 实际的差集（Expected 非空时有效）。
	Diff CatalogDiff
	// PingErr ping 探测的错误（**不代表不可达**——server 可能没实现 ping；
	// 真正的连通性判据是列举成功）。留在这里供诊断。
	PingErr error
	// Kind 整体失败的错误分类（Reachable==false 时有效）。
	Kind ErrorKind
	// Err 整体失败的原始错误。
	Err error
	// Cached 本次结果是否来自 TTL 缓存。
	Cached bool
	// At 探测时刻。
	At time.Time
}

// Failed 失败的工具条目（Status != ToolOK）。
func (r SelfcheckResult) Failed() []ToolCheck {
	var out []ToolCheck
	for _, t := range r.Tools {
		if t.Status != ToolOK {
			out = append(out, t)
		}
	}
	return out
}

// Selfchecker 带 TTL 缓存的自检器。
//
// 用法（部署机上的常驻自检）：
//
//	sc := NewSelfchecker()
//	res := sc.Check(ctx, client, SelfcheckOptions{Server: "fs", Expected: exp})
//
// 零值不可用——用 NewSelfchecker 构造。
type Selfchecker struct {
	mu    sync.Mutex
	cache map[string]selfcheckEntry
	// now 可注入（测试用；nil = time.Now）。
	now func() time.Time
}

type selfcheckEntry struct {
	result SelfcheckResult
	expire time.Time
}

// NewSelfchecker 构造自检器。
func NewSelfchecker() *Selfchecker {
	return &Selfchecker{cache: map[string]selfcheckEntry{}}
}

// Check 对单个 server 做自检：拉工具目录 + 探连通性 + 逐工具核状态。
//
// client 非 nil 时用它拉目录与探活；nil 时只做「声明面 vs 已有目录」的核，
// 不发任何请求（离线比对模式）。
func (s *Selfchecker) Check(ctx context.Context, cli client.MCPClient, opts SelfcheckOptions) SelfcheckResult {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultSelfcheckTimeout
	}
	// TTL 语义与字段 doc/CLI help 对齐（oagentkit/mcpkit#45）：<= 0 表示
	// 不缓存（每次都实拉）。零值不再重映射为 DefaultSelfcheckTTL——
	// 此前「TTL=0 文档承诺不缓存、实现给 30s」，巡检方按文档传 0 拿到的是
	// Cached=true 的陈旧结论。要默认缓存请显式传 DefaultSelfcheckTTL。
	if opts.TTL < 0 {
		opts.TTL = 0
	}
	now := s.now
	if now == nil {
		now = time.Now
	}

	// 缓存命中：直接返回（连通性结论也一并复用——TTL 内的目录视为静态）。
	// 键 = server 名 + **声明面指纹**（mcpkit#109/#113）：结果里的 Tools/Diff/
	// Expected/逐工具探活结论都是按本次 opts 声明面派生的，键只有 server 名
	// 会让 TTL 内第二个调用方（不同 Expected/ProbeTools/ProbeArgs）拿到
	// 第一家的结论还带 Cached=true 背书。
	if opts.TTL > 0 {
		if key, ok := selfcheckCacheKey(opts); ok {
			s.mu.Lock()
			e, hit := s.cache[key]
			s.mu.Unlock()
			if hit && now().Before(e.expire) {
				r := e.result
				r.Cached = true
				return r
			}
		}
	}

	res := s.probe(ctx, cli, opts)
	res.At = now()
	// 不可达结论不入 TTL 缓存（oagentkit/mcpkit#44 同源）：一次瞬断被缓存
	// 30s = 恢复不被感知、在线自检命中 down 陈旧结论。可达但存在工具级失败
	// （ToolFailed）同样不入缓存（oagentkit/mcpkit#211）：一次瞬时工具故障
	// 不得污染健康面整个 TTL 窗口，恢复须即时可见。目录（reachable、无
	// 工具级失败且声明面可序列化时）才享受 TTL 静态假设。
	if key, cacheable := selfcheckCacheKey(opts); opts.TTL > 0 && res.Reachable && cacheable && !hasToolFailed(res) {
		s.mu.Lock()
		if s.cache == nil {
			s.cache = map[string]selfcheckEntry{}
		}
		// 顺带清过期条目：键带声明面指纹后同 server 可有多条（不同调用方
		// 不同 Expected），不做惰性清理缓存会随指纹组合无限增长。
		t := now()
		for k, e := range s.cache {
			if t.After(e.expire) {
				delete(s.cache, k)
			}
		}
		s.cache[key] = selfcheckEntry{result: res, expire: res.At.Add(opts.TTL)}
		s.mu.Unlock()
	}
	return res
}

// hasToolFailed 结果里是否存在工具级失败（ToolFailed）——此类结论不入 TTL
// 缓存（oagentkit/mcpkit#211），与不可达结论同一「失败不入缓存」纪律。
func hasToolFailed(res SelfcheckResult) bool {
	for _, tc := range res.Tools {
		if tc.Status == ToolFailed {
			return true
		}
	}
	return false
}

// selfcheckCacheKey TTL 缓存键：server 名 + 声明面指纹（Expected / ProbeTools /
// ProbeArgs / Initialize——都会改变派生判定或连通结论）。json.Marshal 对
// struct 字段序固定、map 键排序，指纹确定；键带 NUL 分隔防名与指纹拼接歧义。
//
// 第二返回值 cacheable=false 表示声明面无法序列化（ProbeArgs 含 func/chan 等，
// oagentkit/mcpkit#208）：此时不产生可共享的键——此前退化键只保留
// ProbeTools/Initialize 两个布尔、Expected 与 ProbeArgs 内容塌缩成常量，
// 不同声明的调用方命中同一条缓存并带 Cached=true 背书。不可序列化即不缓存。
func selfcheckCacheKey(opts SelfcheckOptions) (string, bool) {
	fp, err := json.Marshal(struct {
		Expected   Catalog
		ProbeTools bool
		ProbeArgs  map[string]any
		Initialize bool
	}{opts.Expected, opts.ProbeTools, opts.ProbeArgs, opts.Initialize})
	if err != nil {
		return "", false
	}
	return opts.Server + "\x00" + string(fp), true
}

// isNilClient 报告自检 client 是否为 nil 或 typed-nil（接口非 nil、持有 nil
// 指针）：只判 cli == nil 会放行 typed-nil，随后 cli.Ping/Initialize 在 nil
// 接收者上 panic（判据与 oagentkit 各仓 isNilValue/isNilLogger 同形）。
func isNilClient(c client.MCPClient) bool {
	if c == nil {
		return true
	}
	rv := reflect.ValueOf(c)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice, reflect.Interface, reflect.Func:
		return rv.IsNil()
	}
	return false
}

// probe 实拉目录 + 探活 + 逐工具核状态。
func (s *Selfchecker) probe(ctx context.Context, cli client.MCPClient, opts SelfcheckOptions) SelfcheckResult {
	res := SelfcheckResult{Server: opts.Server, At: time.Now()}
	res.Expected = opts.Expected

	if isNilClient(cli) {
		// 离线模式：无 client 可用，声明面工具标 unreachable——与在线不可达
		// 路径（markAllUnknown）同语义，兑现「server 不可达 ≠ 工具缺失」的
		// 不变量与 Check doc「只做声明面 vs 已有目录的核」（oagentkit/mcpkit#44）：
		// 此前标 missing（契约故障）且结果按默认 TTL 入缓存——30s 内同 server
		// 的在线自检命中 down 陈旧结论，把依赖故障放大成契约故障。
		res.Reachable = false
		res.Kind = KindUnreachable
		res.Err = fmt.Errorf("mcp: 自检未提供 client（离线模式）")
		res.Tools = markAllUnknown(opts.Expected.Tools, res.Err)
		res.Diff = Diff(opts.Expected, res.Catalog)
		return res
	}

	cctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	// ⓪ 可选的 initialize 握手（调用方传裸 client 时用）。
	if opts.Initialize {
		initReq := mcp.InitializeRequest{}
		initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
		initReq.Params.ClientInfo = mcp.Implementation{Name: "mcp-selfcheck", Version: "0.1.0"}
		if _, err := cli.Initialize(cctx, initReq); err != nil {
			res.Reachable = false
			res.Kind = ClassifyError(err)
			res.Err = err
			res.Tools = markAllUnknown(opts.Expected.Tools, err)
			res.Diff = Diff(opts.Expected, res.Catalog)
			return res
		}
	}

	// ① 连通性探测：**先 ping，ping 失败回退到列举**。
	//
	// 为什么不能「ping 失败 = 连不上」：ping 并非所有 server 都支持
	// （实测 in-process client 未 Initialize 时 ping 直接报
	// "client not initialized"，而它其实活得好好的）。
	// 只认 ping 会把「server 活着但没实现/没初始化 ping」误判成 down。
	//
	// 判定口径：**列举成功 = 连通**（列举是 MCP 的必备能力）。
	// 两者都失败 ⇒ 不可达。
	pingErr := cli.Ping(cctx)
	res.PingErr = pingErr

	// ② 拉工具目录（同时充当连通性的权威判据）。
	listRes, listErr := cli.ListTools(cctx, mcp.ListToolsRequest{})
	if listErr != nil {
		res.Reachable = false
		res.Kind = ClassifyError(listErr)
		res.Err = listErr
		// 工具状态：server 不可达 ⇒ 全部「未知」，**不能**标 missing。
		// 理由：missing 是「server 说没有这个工具」，不可达是「server 没应答」，
		// 两者语义不同——把不可达算成 missing 会让「依赖故障被放大成
		// 契约故障」（下游踩过的坑）。
		res.Tools = markAllUnknown(opts.Expected.Tools, listErr)
		res.Diff = Diff(opts.Expected, res.Catalog)
		return res
	}
	res.Reachable = true
	names := make([]string, 0, len(listRes.Tools))
	for _, t := range listRes.Tools {
		names = append(names, t.Name)
	}
	res.Catalog = NewCatalog(opts.Server, names)
	res.Expected = opts.Expected

	// ③ 逐工具核状态。
	have := make(map[string]struct{}, len(names))
	for _, n := range names {
		have[n] = struct{}{}
	}
	// 声明面里的工具：目录没有 → missing。
	for _, want := range opts.Expected.Tools {
		if _, ok := have[want]; !ok {
			res.Tools = append(res.Tools, ToolCheck{
				Tool:   want,
				Status: ToolMissing,
				Kind:   KindToolMissing,
				Reason: fmt.Sprintf("声明要用的工具 %q 不在 server 目录里", want),
			})
		}
	}
	// 目录里的工具：默认 ok（连通即目录可见）；ProbeTools 时逐个实调。
	// 预算纪律（oagentkit/mcpkit#143）：cctx 是整轮共享预算——探针循环内预算
	// 耗尽时，剩余工具与中途超时的工具一律标 ToolUnreachable（状态未知），
	// **不得**标 ToolFailed：本地预算不够 ≠ 工具坏了，两者的处置动作不同
	//（调预算 vs 修工具）；且 ToolFailed + KindUnreachable 的组合（本地超时
	// 被 ClassifyError 归 unreachable）会让 Status 与 Kind 自相矛盾、误导
	// 监控分桶。
	for _, n := range names {
		if opts.ProbeTools {
			if err := cctx.Err(); err != nil {
				res.Tools = append(res.Tools, ToolCheck{
					Tool:   n,
					Status: ToolUnreachable,
					Kind:   KindUnreachable,
					Reason: "探针预算耗尽（未逐个核实，不等于工具坏了）",
					Err:    err,
				})
				continue
			}
			if err := probeTool(cctx, cli, n, opts.ProbeArgs); err != nil {
				if cctx.Err() != nil {
					// 整轮预算在本次调用中途耗尽：结论是「未知」而非「调用失败」
					res.Tools = append(res.Tools, ToolCheck{
						Tool:   n,
						Status: ToolUnreachable,
						Kind:   KindUnreachable,
						Reason: "探针预算耗尽（调用未完成，工具状态未知）",
						Err:    err,
					})
					continue
				}
				res.Tools = append(res.Tools, ToolCheck{
					Tool:   n,
					Status: ToolFailed,
					Kind:   ClassifyError(err),
					Reason: err.Error(),
					Err:    err,
				})
				continue
			}
		}
		res.Tools = append(res.Tools, ToolCheck{Tool: n, Status: ToolOK})
	}
	slices.SortFunc(res.Tools, func(a, b ToolCheck) int { return cmp.Compare(a.Tool, b.Tool) })
	res.Diff = Diff(opts.Expected, res.Catalog)
	return res
}

// probeTool 单工具调用探针：确认「工具在但调不通」这类情形。
func probeTool(ctx context.Context, cli client.MCPClient, name string, args map[string]any) error {
	raw := []byte("{}")
	if len(args) > 0 {
		b, err := json.Marshal(args)
		if err != nil {
			return err
		}
		raw = b
	}
	res, err := cli.CallTool(ctx, mcp.CallToolRequest{
		Request: mcp.Request{Method: "tools/call"},
		Params:  mcp.CallToolParams{Name: name, Arguments: raw},
	})
	if err != nil {
		return err
	}
	if res != nil && res.IsError {
		// payload 存**完整 CallToolResult 信封**（mcpkit#110/#112）：与
		// catalog.go 正常路径同形态——此前存 content[0] 裸文本，同名
		// ToolResultError 三种 payload 形态并存（信封/裸文本/空串），按契约
		// 解析信封的消费方对后两种静默拿空。json.Marshal 对 mark3labs 信封
		// 总能成功（Content 各实现都带 JSON tag），失败分支仅为防御。
		b, merr := json.Marshal(res)
		if merr != nil {
			return fmt.Errorf("mcp: 探测工具 %s 返回 isError 且信封序列化失败: %w", name, merr)
		}
		return &ToolResultError{payload: b}
	}
	return nil
}

// markAllUnknown 全部标「状态未知」（server 不可达 ≠ 工具缺失）。
func markAllUnknown(names []string, err error) []ToolCheck {
	out := make([]ToolCheck, 0, len(names))
	for _, n := range names {
		out = append(out, ToolCheck{
			Tool:   n,
			Status: ToolUnreachable,
			Kind:   KindUnreachable,
			Reason: "server 不可达，工具状态未知（不等于缺失）",
			Err:    err,
		})
	}
	return out
}
