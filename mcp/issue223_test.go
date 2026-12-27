package mcp

// 回归测试：分页型 server 的工具面不得只取第一页（oagentkit/mcpkit#223）。
// 此前 fetchRawToolsList 只发一页且丢弃 nextCursor——Pool.Tools/AllowAll 静默
// 丢工具、DisclosureGate 把真实存在的目录内工具判 terminal_denied、自检误报
// ToolMissing。修法：raw 通道循环跟随 nextCursor 合并全部页，重复游标/页数
// 失控 fail-closed；typed 通道已由 mcp-go Client.ListTools 自动翻页。
//
// 本文件用真实 streamable HTTP server（mcp-go 服务端分页）端到端验证，
// 并用假 transport 单元测试游标透传与 fail-closed 两个边界。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// pagedToolNames 分页型 server 的目录（3 个工具，limit=2 → 2 页）。
var pagedToolNames = []string{"tool_a", "tool_b", "tool_c"}

// pagedToolsServer 起分页型 streamable HTTP server（WithPaginationLimit）。
func pagedToolsServer(t *testing.T, limit int) *httptest.Server {
	t.Helper()
	srv := server.NewMCPServer("paged", "1.0.0",
		server.WithToolCapabilities(false),
		server.WithPaginationLimit(limit))
	for _, name := range pagedToolNames {
		n := name
		srv.AddTool(mcp.NewTool(n,
			mcp.WithDescription("paged probe "+n),
			mcp.WithString("q"),
		), func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return mcp.NewToolResultText(n), nil
		})
	}
	ts := httptest.NewServer(server.NewStreamableHTTPServer(srv))
	t.Cleanup(ts.Close)
	return ts
}

// TestRawToolsListFollowsNextCursor_Issue223 raw 通道（生产建连路径）必须翻完
// 全部页：合并后 3 个工具齐全、逐条 schema 原文仍无损；typed 回退通道同面。
func TestRawToolsListFollowsNextCursor_Issue223(t *testing.T) {
	ts := pagedToolsServer(t, 2)
	cli, tr := dialFidelity(t, ts)
	ctx := context.Background()

	raw, err := fetchRawToolsList(ctx, tr, cli.ProtocolVersion())
	if err != nil {
		t.Fatalf("raw fetch: %v", err)
	}
	entries, err := parseRawToolsList(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(entries) != len(pagedToolNames) {
		t.Fatalf("raw 通道应翻完全部页得 %d 个工具，实得 %d（回归即只取第一页）: %+v",
			len(pagedToolNames), len(entries), entries)
	}
	for i, want := range pagedToolNames {
		if entries[i].tool.Name != want {
			t.Errorf("entries[%d].tool.Name = %q, want %q", i, entries[i].tool.Name, want)
		}
		// 保真：每条工具的 inputSchema 原文保留（含属性 q），不是分页合并后的合成体。
		if !strings.Contains(string(entries[i].rawInput), `"q"`) {
			t.Errorf("entries[%d] rawInput 丢失属性 q: %s", i, entries[i].rawInput)
		}
	}

	// typed 回退通道（tr=nil）：mcp-go ListTools 自动翻页，同面齐全。
	typed, err := listTools(ctx, cli, nil, "", 10*time.Second)
	if err != nil {
		t.Fatalf("typed listTools: %v", err)
	}
	if len(typed) != len(pagedToolNames) {
		t.Fatalf("typed 通道应得 %d 个工具，实得 %d", len(pagedToolNames), len(typed))
	}
	for i, want := range pagedToolNames {
		if typed[i].tool.Name != want {
			t.Errorf("typed[%d].tool.Name = %q, want %q", i, typed[i].tool.Name, want)
		}
	}
}

// TestPagedServerDownstreamRegressions_Issue223 分页型 server 经 Pool.Tools
// 装配后：AllowAll 不丢工具；DisclosureGate 不把目录内工具误判 terminal_denied
// （应为 retryable_denied）；Selfchecker 对完整目录不误报 ToolMissing。
func TestPagedServerDownstreamRegressions_Issue223(t *testing.T) {
	ts := pagedToolsServer(t, 2)
	ctx := context.Background()

	p := NewPool(ServerConfig{Name: "paged", URL: ts.URL + "/mcp", Timeout: 5 * time.Second})
	t.Cleanup(func() { _ = p.Close(context.Background()) })

	res, err := p.Tools(ctx, []ToolSpec{{Server: "paged", AllowAll: true}})
	if err != nil {
		t.Fatalf("Pool.Tools: %v", err)
	}
	if len(res.Failed) != 0 {
		t.Fatalf("Pool.Tools 不应有失败 server: %+v", res.Failed)
	}
	if len(res.Tools) != len(pagedToolNames) {
		t.Fatalf("AllowAll 应装配 %d 个工具，实得 %d（回归即 Pool.Tools 静默丢工具）",
			len(pagedToolNames), len(res.Tools))
	}
	got := make(map[string]bool, len(res.Tools))
	for _, bt := range res.Tools {
		info, ierr := bt.Info(ctx)
		if ierr != nil {
			t.Fatalf("Info: %v", ierr)
		}
		got[info.Name] = true
	}
	for _, want := range pagedToolNames {
		if !got[qualifiedName("paged", want)] {
			t.Errorf("Pool.Tools 缺少工具 %s，实得 %v", qualifiedName("paged", want), got)
		}
	}

	// 复核：第二次 Tools 命中缓存仍齐全（列举结果整份缓存，不残留半页）。
	res2, err := p.Tools(ctx, []ToolSpec{{Server: "paged", AllowAll: true}})
	if err != nil {
		t.Fatalf("Pool.Tools 二次: %v", err)
	}
	if len(res2.Tools) != len(pagedToolNames) {
		t.Fatalf("二次 Tools 应仍为 %d 个工具，实得 %d", len(pagedToolNames), len(res2.Tools))
	}

	// DisclosureGate：tool_c 位于第二页，此前目录缺它 → terminal_denied；
	// 修后目录内未披露 → retryable_denied。
	catalog := NewCatalog("paged", pagedToolNames)
	gate := NewDisclosureGate(catalog, []string{"tool_a", "tool_b"})
	v := gate.Check(ctx, "tool_c")
	if v.State != DisclosureRetryableDenied {
		t.Fatalf("目录内工具 tool_c 应判 retryable_denied，实得 %q（回归即误判 terminal_denied）", v.State)
	}

	// Selfchecker：typed 通道拉目录（自动翻页）对照完整声明面 → 无差异、无缺失。
	cli, _ := dialFidelity(t, ts)
	sc := NewSelfchecker()
	sres := sc.Check(ctx, cli, SelfcheckOptions{
		Server:   "paged",
		Timeout:  5 * time.Second,
		Expected: catalog,
	})
	if !sres.Reachable {
		t.Fatalf("paged server 应可达: %v", sres.Err)
	}
	if !sres.Diff.Equal() {
		t.Fatalf("完整目录自检不应有差异: missing=%v extra=%v", sres.Diff.Missing, sres.Diff.Extra)
	}
	for _, tc := range sres.Tools {
		if tc.Status == ToolMissing {
			t.Errorf("分页目录下不应误报 ToolMissing: %+v", tc)
		}
	}
}

// fakeListTransport 只覆写 SendRequest 的假 transport（白盒驱动 fetchRawToolsList
// 的游标/页数边界）；嵌入 transport.Interface 使其余方法不可达即可。
type fakeListTransport struct {
	transport.Interface
	cursors []string
	page    func(cursor string) (json.RawMessage, error)
}

func (f *fakeListTransport) SendRequest(_ context.Context, req transport.JSONRPCRequest) (*transport.JSONRPCResponse, error) {
	var cursor string
	if params, ok := req.Params.(map[string]any); ok {
		cursor, _ = params["cursor"].(string)
	}
	f.cursors = append(f.cursors, cursor)
	result, err := f.page(cursor)
	if err != nil {
		return nil, err
	}
	return &transport.JSONRPCResponse{
		JSONRPC: mcp.JSONRPC_VERSION,
		ID:      req.ID,
		Result:  result,
	}, nil
}

func pagedRawResult(nextCursor string, names ...string) json.RawMessage {
	tools := make([]map[string]any, 0, len(names))
	for _, n := range names {
		tools = append(tools, map[string]any{"name": n, "inputSchema": map[string]any{"type": "object"}})
	}
	body := map[string]any{"tools": tools}
	if nextCursor != "" {
		body["nextCursor"] = nextCursor
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return raw
}

// TestFetchRawToolsListCursorPropagation_Issue223 游标参数如实透传：两页合并
// 结果含全部工具，且第二页请求确实带上了第一页返回的 cursor。
func TestFetchRawToolsListCursorPropagation_Issue223(t *testing.T) {
	ft := &fakeListTransport{
		page: func(cursor string) (json.RawMessage, error) {
			if cursor == "" {
				return pagedRawResult("page-2", "a", "b"), nil
			}
			if cursor == "page-2" {
				return pagedRawResult("", "c"), nil
			}
			return nil, fmt.Errorf("意外 cursor %q", cursor)
		},
	}
	raw, err := fetchRawToolsList(context.Background(), ft, "")
	if err != nil {
		t.Fatalf("fetchRawToolsList: %v", err)
	}
	entries, err := parseRawToolsList(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(entries) != 3 {
		t.Fatalf("应合并 3 个工具，实得 %d", len(entries))
	}
	if len(ft.cursors) != 2 || ft.cursors[0] != "" || ft.cursors[1] != "page-2" {
		t.Fatalf("游标透传异常: %v", ft.cursors)
	}
}

// TestFetchRawToolsListRejectsRepeatedCursor_Issue223 server 不前进（重复游标）
// 必须报错 fail-closed，不得静默截断或死循环。
func TestFetchRawToolsListRejectsRepeatedCursor_Issue223(t *testing.T) {
	ft := &fakeListTransport{
		page: func(string) (json.RawMessage, error) {
			return pagedRawResult("same", "a"), nil
		},
	}
	_, err := fetchRawToolsList(context.Background(), ft, "")
	if err == nil {
		t.Fatal("重复游标应报错 fail-closed")
	}
	if !strings.Contains(err.Error(), "游标未前进") {
		t.Fatalf("错误应指明重复游标，实得: %v", err)
	}
	if len(ft.cursors) != 2 {
		t.Fatalf("应在第二次请求后即中止（实发 %d 次）", len(ft.cursors))
	}
}

// TestFetchRawToolsListPageCap_Issue223 每页都换新游标但永远翻不完 → 页数上限
// 报错 fail-closed（不让失控 server 拖死连接）。
func TestFetchRawToolsListPageCap_Issue223(t *testing.T) {
	ft := &fakeListTransport{
		page: func(cursor string) (json.RawMessage, error) {
			return pagedRawResult("c-"+strings.Repeat("x", len(cursor)+1), "a"), nil
		},
	}
	_, err := fetchRawToolsList(context.Background(), ft, "")
	if err == nil {
		t.Fatal("页数失控应报错 fail-closed")
	}
	if !strings.Contains(err.Error(), "上限") {
		t.Fatalf("错误应指明页数上限，实得: %v", err)
	}
	if len(ft.cursors) != maxRawToolsListPages {
		t.Fatalf("应恰在 %d 页后中止，实发 %d 次", maxRawToolsListPages, len(ft.cursors))
	}
}
