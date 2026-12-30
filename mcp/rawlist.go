// 有线 schema 保真通道（v0.12.5）：mcp-go 类型化 Tool 只是 JSON Schema 的有限投影
// （v1.1.1 时 ToolArgumentsSchema 仅五类键，outputSchema 的 anyOf/oneOf 联合声明经
// 类型化 tools/list 即残废；v1.10.0 起 ToolOutputSchema 已保留 anyOf，但类型化仍然
// 不等于 wire 原文）。
// 建连路径本就自建 transport（dialStdio/dialHTTP），句柄入 connState 后 tools/list
// 走原始 JSON-RPC 自解析，双 schema 无损；transport 未登记（测试注入 InProcess
// client 等）自动回落类型化通道，outputSchema 置空——宁缺勿假。
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/oekit/concurrency/async"
)

// sharedIDTransport 单源 request-ID 分配器（oagentkit/mcpkit#65）。
//
// 背景：raw 目录通道与 mcp-go 类型化 client 写向**同一条 transport**，但两套
// 互不知晓的计数器（此前：raw 用包级全局、typed 用 per-client，都从 1 起步的
// 稠密小整数）必然重号——stdio transport 按 request.ID 键路由响应，同号在途
// 注册**静默覆盖**（后写胜）、无匹配应答**静默丢弃**：typed 调用挂死到 ctx
// 超时、raw 列举收到串台的 tools/call 结果解析出 0 条目 + nil error 把空目录
// 写进缓存（grantsAll 场景该 server 全部工具静默消失）、tools/call 收到串台的
// tools/list 结果（LLM 拿到空信封当工具输出）。
//
// 修法：建连单点（dialStdio/dialHTTP）把 transport 包进本类型——**该连接上
// 所有**出站请求的 wire ID 都从同一个原子计数器取号（类型化 client 自带的
// per-client 计数器在包装器上被改写，不再上 wire）。SendRequest 同步返回，
// 改号/还原对调用方无感：请求侧覆盖 ID、响应侧还原调用方原始 ID（typed
// client 的响应对账/追踪按它的 ID 走）。
//
// 稠密小整数从 1 起步（与 JSON 数字 float64 解析路径相容，无 2^53 失真面）。
// 取消语义（oagentkit/mcpkit#233）：MCP 2026-07-28 §Cancellation 要求 stdio
// 客户端发 notifications/cancelled 引用被取消请求的 ID（stdio 没有可关闭的
// per-request 流）。mcp-go client 的取消钩子在 SendRequest 返回后触发，且按
// transport 类型断言跳过 HTTPConnection；raw 目录通道更是直接调 SendRequest
// 绕过 client。本包装器在 SendRequest 因 ctx 取消/超时返回时为非 HTTP 传输
// 统一补发取消通知（引用改号后的 wire ID），并抑制 mcp-go 随后以调用方原始
// ID 发出的重复通知；HTTP 传输的取消由关闭请求流承担，不发通知。
//
// 能力面（BidirectionalInterface / HTTPConnection / RequiresLegacyProtocol）
// 按 inner 动态暴露（wrapSharedID，参照 mcp-go LoggingTransport）：stdio 不得
// 冒充 HTTPConnection——否则 mcp-go cancelRequest 的类型断言恒命中，stdio
// 上永不发 notifications/cancelled（oagentkit/mcpkit#233）。
type sharedIDTransport struct {
	transport.Interface
	next atomic.Int64

	// autoCancelled 自动补发过取消的调用方 request ID（key 为 RequestId.String()）
	// → 记录时间。mcp-go typed 调用在 SendRequest 返回后还会经 client.cancelRequest
	// 再发一次同请求的取消通知（requestId 是调用方原始 ID，未改号）；命中本表即
	// 抑制转发，避免重复通知与未改号 ID 上 wire。条目按 TTL 清理（raw 通道没有
	// follow-up，不会来消费），保证有界。
	cancelMu      sync.Mutex
	autoCancelled map[string]time.Time
	// pendingCancels 在飞的取消通知发送（chan 在发送 goroutine 完成时关闭）：
	// Close 先 drain 再关底层传输（oagentkit/mcpkit#247）——此前取消通知经
	// GoSafe 异步发送，与 Pool.catalogFor 列举预算到期时的同步 evict（Close
	// 关闭 stdin/终止子进程）无 happens-before，通知总输给连接拆除。与
	// autoCancelled 同受 cancelMu 保护。
	pendingCancels map[chan struct{}]struct{}
}

const (
	// sharedIDCancelTTL 自动取消标记的保留窗口（覆盖 mcp-go cancelRequest 的
	// 5s 通知超时并留余量）；过期条目在下次插入时清理。
	sharedIDCancelTTL = 30 * time.Second
	// sharedIDCancelSendTimeout 取消通知发送预算（与 mcp-go cancelNotificationTimeout 同量级）。
	sharedIDCancelSendTimeout = 5 * time.Second
	// sharedIDCancelDrainTimeout Close 前等待在飞取消通知发送完成的预算
	//（短预算：通知是 best-effort，不应把连接拆除无限期拖住；oagentkit/mcpkit#247）。
	sharedIDCancelDrainTimeout = 500 * time.Millisecond
)

// SendRequest 改号转发：wire ID 单源分配，响应 ID 还原为调用方原值。
// ctx 取消/超时导致 inner 返回错误时，非 HTTP 传输补发 notifications/cancelled
// （引用 wire ID；oagentkit/mcpkit#233）。
func (s *sharedIDTransport) SendRequest(ctx context.Context, request transport.JSONRPCRequest) (*transport.JSONRPCResponse, error) {
	callerID := request.ID
	// ctx 在发送前已结束 ⇒ 请求未上 wire，无物可取消（对齐 mcp-go sendRequest：
	// 已结束 ctx 的请求不发送，因此也不发取消通知）。
	preCanceled := ctx.Err() != nil
	wireID := mcp.NewRequestId(s.next.Add(1))
	request.ID = wireID
	resp, err := s.Interface.SendRequest(ctx, request)
	if resp != nil {
		resp.ID = callerID
	}
	// 非 HTTP 传输（stdio）取消须发 notifications/cancelled（MCP 2026-07-28
	// §Cancellation）；HTTP 连接由关闭请求流承担取消，不发通知。
	if _, isHTTP := s.Interface.(transport.HTTPConnection); !isHTTP &&
		err != nil && ctx.Err() != nil && !preCanceled && isCancellableRequest(request) {
		s.sendCancelled(ctx, callerID, wireID)
	}
	return resp, err
}

// SendNotification 转发通知。mcp-go 对已自动补发取消的调用会再发一条
// notifications/cancelled（requestId 为调用方原始 ID，未改号）——命中自动取消
// 标记即抑制，保证 server 只收到引用 wire ID 的那一条（oagentkit/mcpkit#233）。
// 其余通知原样转发。
func (s *sharedIDTransport) SendNotification(ctx context.Context, notification mcp.JSONRPCNotification) error {
	if notification.Method == string(mcp.MethodNotificationCancelled) {
		if rid, ok := notificationRequestID(notification); ok && s.consumeAutoCancelled(rid) {
			return nil
		}
	}
	return s.Interface.SendNotification(ctx, notification)
}

// sendCancelled 补发 notifications/cancelled（引用改号后的 wire ID）。调用方已
// 拿到取消错误，通知是 best-effort：用 WithoutCancel+超时在 GoSafe 里发，不阻塞
// 调用方（与 mcp-go cancelRequest「off the caller's path」同口径）。
func (s *sharedIDTransport) sendCancelled(ctx context.Context, callerID, wireID mcp.RequestId) {
	s.markAutoCancelled(callerID)
	reason := ctx.Err().Error()
	notification := mcp.JSONRPCNotification{
		JSONRPC: mcp.JSONRPC_VERSION,
		Notification: mcp.Notification{
			Method: string(mcp.MethodNotificationCancelled),
			Params: mcp.NotificationParams{
				AdditionalFields: map[string]any{"requestId": wireID, "reason": reason},
			},
		},
	}
	baseCtx := context.WithoutCancel(ctx)
	done := make(chan struct{})
	s.trackPendingCancel(done)
	async.GoSafe(func() {
		defer s.finishPendingCancel(done)
		sendCtx, cancel := context.WithTimeout(baseCtx, sharedIDCancelSendTimeout)
		defer cancel()
		if err := s.Interface.SendNotification(sendCtx, notification); err != nil {
			return // best-effort：调用方已拿到取消错误，无观测出口可回报
		}
	})
}

// trackPendingCancel 登记一次在飞取消通知发送（Close 据此 drain）。
func (s *sharedIDTransport) trackPendingCancel(done chan struct{}) {
	s.cancelMu.Lock()
	if s.pendingCancels == nil {
		s.pendingCancels = make(map[chan struct{}]struct{})
	}
	s.pendingCancels[done] = struct{}{}
	s.cancelMu.Unlock()
}

// finishPendingCancel 注销在飞取消发送并唤醒 drain 等待者。
func (s *sharedIDTransport) finishPendingCancel(done chan struct{}) {
	s.cancelMu.Lock()
	delete(s.pendingCancels, done)
	s.cancelMu.Unlock()
	close(done)
}

// Close 先 drain 在飞的取消通知发送（短预算），再关闭底层传输
// （oagentkit/mcpkit#247）。覆盖内嵌 transport.Interface 的 Close：连接拆除
// （Pool evict / 闲置回收 / Pool.Close）此前与异步取消通知无 happens-before，
// 规范 MUST 的 notifications/cancelled 被同步 Close 吞掉；drain 让通知写完
// 再关 stdin。
func (s *sharedIDTransport) Close() error {
	s.drainPendingCancels(sharedIDCancelDrainTimeout)
	return s.Interface.Close()
}

// drainPendingCancels 等待快照的在飞取消发送完成，总等待上限 timeout。
func (s *sharedIDTransport) drainPendingCancels(timeout time.Duration) {
	s.cancelMu.Lock()
	if len(s.pendingCancels) == 0 {
		s.cancelMu.Unlock()
		return
	}
	pending := make([]chan struct{}, 0, len(s.pendingCancels))
	for done := range s.pendingCancels {
		pending = append(pending, done)
	}
	s.cancelMu.Unlock()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for _, done := range pending {
		select {
		case <-done:
		case <-timer.C:
			return
		}
	}
}

// markAutoCancelled 登记自动补发取消的调用方 ID（并清理过期条目）。
func (s *sharedIDTransport) markAutoCancelled(callerID mcp.RequestId) {
	key := callerID.String()
	now := time.Now()
	s.cancelMu.Lock()
	if s.autoCancelled == nil {
		s.autoCancelled = make(map[string]time.Time)
	}
	for k, ts := range s.autoCancelled {
		if now.Sub(ts) > sharedIDCancelTTL {
			delete(s.autoCancelled, k)
		}
	}
	s.autoCancelled[key] = now
	s.cancelMu.Unlock()
}

// consumeAutoCancelled 查询并消费自动取消标记（mcp-go 重复通知只抑制一次）。
func (s *sharedIDTransport) consumeAutoCancelled(callerID mcp.RequestId) bool {
	key := callerID.String()
	s.cancelMu.Lock()
	defer s.cancelMu.Unlock()
	if _, ok := s.autoCancelled[key]; !ok {
		return false
	}
	delete(s.autoCancelled, key)
	return true
}

// notificationRequestID 取 notifications/cancelled params 里的 requestId（mcp-go
// client 放的是 mcp.RequestId；也兼容常见 JSON 标量形态）。
func notificationRequestID(notification mcp.JSONRPCNotification) (mcp.RequestId, bool) {
	raw, ok := notification.Params.AdditionalFields["requestId"]
	if !ok {
		return mcp.RequestId{}, false
	}
	switch v := raw.(type) {
	case mcp.RequestId:
		return v, true
	case *mcp.RequestId:
		if v == nil {
			return mcp.RequestId{}, false
		}
		return *v, true
	default:
		return mcp.NewRequestId(v), true
	}
}

// isCancellableRequest 是否应发 notifications/cancelled。对齐 mcp-go
// client.cancelRequest 的排除面：握手请求（initialize / server/discover）不得
// 取消；task-augmented 请求由 tasks/cancel 取消，不走 notifications/cancelled。
func isCancellableRequest(request transport.JSONRPCRequest) bool {
	if request.Method == string(mcp.MethodInitialize) || request.Method == string(mcp.MethodServerDiscover) {
		return false
	}
	encoded, err := json.Marshal(request.Params)
	if err != nil {
		return true
	}
	var fields struct {
		Task json.RawMessage "json:\"task\""
	}
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return true
	}
	return len(fields.Task) == 0 || string(fields.Task) == "null"
}

// wrapSharedID 按 inner 实际能力装配 sharedIDTransport 包装器（参照 mcp-go
// LoggingTransport 的可选接口镜像）：只有 inner 实现的能力方法才出现在返回
// 值上——stdio 包装器不得冒充 HTTPConnection（oagentkit/mcpkit#233）。
func wrapSharedID(inner transport.Interface) transport.Interface {
	base := &sharedIDTransport{Interface: inner}
	bidir, isBidir := inner.(transport.BidirectionalInterface)
	httpConn, isHTTP := inner.(transport.HTTPConnection)
	legacy, isLegacy := inner.(interface{ RequiresLegacyProtocol() bool })

	switch {
	case isBidir && isHTTP && isLegacy:
		return &sharedIDBidirHTTPLegacyTransport{
			sharedIDBidirHTTPTransport: &sharedIDBidirHTTPTransport{
				sharedIDBidirTransport: &sharedIDBidirTransport{sharedIDTransport: base, bidir: bidir},
				http:                   httpConn,
			},
			legacy: legacy,
		}
	case isBidir && isHTTP:
		return &sharedIDBidirHTTPTransport{
			sharedIDBidirTransport: &sharedIDBidirTransport{sharedIDTransport: base, bidir: bidir},
			http:                   httpConn,
		}
	case isBidir && isLegacy:
		return &sharedIDBidirLegacyTransport{
			sharedIDBidirTransport: &sharedIDBidirTransport{sharedIDTransport: base, bidir: bidir},
			legacy:                 legacy,
		}
	case isBidir:
		return &sharedIDBidirTransport{sharedIDTransport: base, bidir: bidir}
	case isHTTP && isLegacy:
		return &sharedIDHTTPLegacyTransport{
			sharedIDHTTPTransport: &sharedIDHTTPTransport{sharedIDTransport: base, http: httpConn},
			legacy:                legacy,
		}
	case isHTTP:
		return &sharedIDHTTPTransport{sharedIDTransport: base, http: httpConn}
	case isLegacy:
		return &sharedIDLegacyTransport{sharedIDTransport: base, legacy: legacy}
	default:
		return base
	}
}

// sharedIDBidirTransport 在 inner 支持 BidirectionalInterface 时暴露
// SetRequestHandler（elicitation 等带外请求通道）。
type sharedIDBidirTransport struct {
	*sharedIDTransport
	bidir transport.BidirectionalInterface
}

// SetRequestHandler 转发带外请求处理器注册。
func (s *sharedIDBidirTransport) SetRequestHandler(handler transport.RequestHandler) {
	s.bidir.SetRequestHandler(handler)
}

// sharedIDHTTPTransport 在 inner 是 HTTPConnection 时暴露 SetProtocolVersion
// （现代 HTTP 连接的逐请求版本头）。
type sharedIDHTTPTransport struct {
	*sharedIDTransport
	http transport.HTTPConnection
}

// SetProtocolVersion 转发协商版本回写。
func (s *sharedIDHTTPTransport) SetProtocolVersion(version string) {
	s.http.SetProtocolVersion(version)
}

// sharedIDLegacyTransport 在 inner 支持 legacy 判定时暴露 RequiresLegacyProtocol。
type sharedIDLegacyTransport struct {
	*sharedIDTransport
	legacy interface{ RequiresLegacyProtocol() bool }
}

// RequiresLegacyProtocol 转发 legacy 判定。
func (s *sharedIDLegacyTransport) RequiresLegacyProtocol() bool {
	return s.legacy.RequiresLegacyProtocol()
}

// sharedIDBidirHTTPTransport 同时支持 BidirectionalInterface 与 HTTPConnection。
type sharedIDBidirHTTPTransport struct {
	*sharedIDBidirTransport
	http transport.HTTPConnection
}

// SetProtocolVersion 转发协商版本回写。
func (s *sharedIDBidirHTTPTransport) SetProtocolVersion(version string) {
	s.http.SetProtocolVersion(version)
}

// sharedIDBidirLegacyTransport 同时支持 BidirectionalInterface 与 legacy 判定。
type sharedIDBidirLegacyTransport struct {
	*sharedIDBidirTransport
	legacy interface{ RequiresLegacyProtocol() bool }
}

// RequiresLegacyProtocol 转发 legacy 判定。
func (s *sharedIDBidirLegacyTransport) RequiresLegacyProtocol() bool {
	return s.legacy.RequiresLegacyProtocol()
}

// sharedIDHTTPLegacyTransport 同时支持 HTTPConnection 与 legacy 判定。
type sharedIDHTTPLegacyTransport struct {
	*sharedIDHTTPTransport
	legacy interface{ RequiresLegacyProtocol() bool }
}

// RequiresLegacyProtocol 转发 legacy 判定。
func (s *sharedIDHTTPLegacyTransport) RequiresLegacyProtocol() bool {
	return s.legacy.RequiresLegacyProtocol()
}

// sharedIDBidirHTTPLegacyTransport 同时支持 BidirectionalInterface、
// HTTPConnection 与 legacy 判定（StreamableHTTP 的能力面全集）。
type sharedIDBidirHTTPLegacyTransport struct {
	*sharedIDBidirHTTPTransport
	legacy interface{ RequiresLegacyProtocol() bool }
}

// RequiresLegacyProtocol 转发 legacy 判定。
func (s *sharedIDBidirHTTPLegacyTransport) RequiresLegacyProtocol() bool {
	return s.legacy.RequiresLegacyProtocol()
}

// maxRawToolsListPages 原始 tools/list 翻页页数上限（防御失控/恶意 server：
// 游标重复已有检测，页数上限兜住「每页都换新游标却永远翻不完」的形态）。
const maxRawToolsListPages = 1000

// rawToolsListPage tools/list 原始结果的翻页面（tools 保留每条原始 JSON，
// 保真语义不变；nextCursor 驱动翻页）。
type rawToolsListPage struct {
	Tools      []json.RawMessage `json:"tools"`
	NextCursor string            `json:"nextCursor,omitempty"`
}

// fetchRawToolsList 原始 tools/list（**跟随 nextCursor 翻完全部页**，汇成一个
// {"tools":[…]} 的 raw 结果——mcpkit#223：此前只发一页且丢弃 nextCursor，
// 分页型 server 的工具面在连接生命周期内静默截断，Pool.Tools/AllowAll 丢工具、
// DisclosureGate 把真实存在的工具判 terminal_denied、自检误报 ToolMissing）。
// 游标重复（server 不前进）或页数失控（> maxRawToolsListPages）即报错
// fail-closed，不静默截断。每页的 wire 原文（inputSchema/outputSchema）原样保留。
func fetchRawToolsList(ctx context.Context, tr transport.Interface, protoVersion string) (json.RawMessage, error) {
	tools := make([]json.RawMessage, 0)
	seen := map[string]struct{}{"": {}}
	cursor := ""
	for page := 0; ; page++ {
		if page >= maxRawToolsListPages {
			return nil, fmt.Errorf("mcp: 原始 tools/list 翻页超过上限 %d 页（server 游标失控？拒绝静默截断）", maxRawToolsListPages)
		}
		raw, err := fetchRawToolsListPage(ctx, tr, protoVersion, cursor)
		if err != nil {
			return nil, err
		}
		var p rawToolsListPage
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("mcp: tools/list 原始解析失败: %w", err)
		}
		tools = append(tools, p.Tools...)
		if p.NextCursor == "" {
			break
		}
		if _, dup := seen[p.NextCursor]; dup {
			return nil, fmt.Errorf("mcp: 原始 tools/list 翻页游标未前进（重复游标 %q），拒绝死循环", p.NextCursor)
		}
		seen[p.NextCursor] = struct{}{}
		cursor = p.NextCursor
	}
	merged, err := json.Marshal(struct {
		Tools []json.RawMessage `json:"tools"`
	}{Tools: tools})
	if err != nil {
		return nil, fmt.Errorf("mcp: 原始 tools/list 合并序列化失败: %w", err)
	}
	return merged, nil
}

// fetchRawToolsListPage 原始 tools/list 单页。cursor 非空时带 cursor 参数。
// protoVersion 为空/旧协议 = 裸请求；现代协议（2026-07-28 起）逐请求要求 _meta
// protocolVersion 与 MCP-Protocol-Version 头双写且一致——与 client.do 的
// applyRequestMeta/applyStandardHeaders 同口径（tools/list 无调用方 _meta，归因键不适用）。
// 每页按当时的 cursor 重算 params/header（标准头覆盖 params 摘要）。
// ID 为占位 0：生产路径 tr 恒为 sharedIDTransport（dial 单点包装），wire ID 由
// 其单源改号；直构 transport 的白盒测试路径单线程串行调用，占位号无碰撞面。
func fetchRawToolsListPage(ctx context.Context, tr transport.Interface, protoVersion, cursor string) (json.RawMessage, error) {
	params := map[string]any{}
	if cursor != "" {
		params["cursor"] = cursor
	}
	header := http.Header{}
	if mcp.IsModernProtocol(protoVersion) {
		params["_meta"] = map[string]any{
			mcp.MetaKeyProtocolVersion: protoVersion,
			// 空对象=无可选能力（server 侧每请求必需键；与 client.effectiveCapabilities
			// 的逐请求快照不同——目录列举不消费可选能力，如实声明空集）。
			mcp.MetaKeyClientCapabilities: map[string]any{},
		}
		encoded, merr := json.Marshal(params)
		if merr == nil {
			for name, value := range mcp.StandardHeaders(protoVersion, mcp.MethodToolsList, encoded) {
				header.Set(name, value)
			}
		}
	}
	resp, err := tr.SendRequest(ctx, transport.JSONRPCRequest{
		JSONRPC: mcp.JSONRPC_VERSION,
		ID:      mcp.NewRequestId(0),
		Method:  "tools/list",
		Params:  params,
		Header:  header,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: 原始 tools/list 失败: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("mcp: 原始 tools/list 被拒: %w", resp.Error.AsError())
	}
	return resp.Result, nil
}

// parseRawToolsList 解析 tools/list result。注解缺省语义与 hintsOf 同源
// （destructive 缺省 true，除非声明只读）。
func parseRawToolsList(raw json.RawMessage) ([]toolEntry, error) {
	var payload struct {
		Tools []struct {
			Name         string          `json:"name"`
			Description  string          `json:"description"`
			InputSchema  json.RawMessage `json:"inputSchema"`
			OutputSchema json.RawMessage `json:"outputSchema"`
			Annotations  *struct {
				ReadOnlyHint    *bool `json:"readOnlyHint"`
				IdempotentHint  *bool `json:"idempotentHint"`
				DestructiveHint *bool `json:"destructiveHint"`
			} `json:"annotations"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("mcp: tools/list 原始解析失败: %w", err)
	}
	entries := make([]toolEntry, 0, len(payload.Tools))
	for _, t := range payload.Tools {
		h := ToolHints{}
		if t.Annotations != nil {
			h.ReadOnly = deref(t.Annotations.ReadOnlyHint)
			h.Idempotent = deref(t.Annotations.IdempotentHint)
			if t.Annotations.DestructiveHint != nil {
				h.Destructive = *t.Annotations.DestructiveHint
			} else if !h.ReadOnly {
				h.Destructive = true
			}
		} else {
			h.Destructive = true
		}
		tool := mcp.Tool{Name: t.Name, Description: t.Description}
		// inputSchema 缺席的 server（极老形态）回落空对象——与类型化通道零值同形
		input := orEmptyObject(t.InputSchema)
		// 指纹单源（oagentkit/mcpkit#66）：typed Unmarshal 尽力回填 InputSchema。
		// 此前 raw 条目的 tool.InputSchema 恒零值（schema 只存 rawInput），而探活
		// 指纹（probeFingerprint）按 json.Marshal(t.InputSchema) 摘要——零值序列化
		// 与类型化反序列化的真实 schema 永不相等，现代协议 server 每次探活都
		// 判「工具面变了」清 catalog（#53 修复自身引入的回归：探活周期驱动的
		// tools/list 风暴 +「连接时一次列举」不变量被打破）。同一份 wire JSON
		// 经两条通道各自 Unmarshal 进同一结构，序列化指纹必相等；Unmarshal 失败
		// 置零值（与类型化通道同败同形）。rawInput 仍保留原文——anyOf 等类型化
		// 表达不了的联合声明无损面（见文件头），指纹只锚类型化可见面（探活侧
		// 也只见该面，同口径即相等）。
		_ = json.Unmarshal(input, &tool.InputSchema)
		entries = append(entries, toolEntry{
			tool:         tool,
			rawInput:     input,
			outputSchema: t.OutputSchema,
			hints:        h,
		})
	}
	return entries, nil
}

func deref(b *bool) bool { return b != nil && *b }

func orEmptyObject(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}
