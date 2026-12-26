package mcp

// 回归测试：ProbeTools=true 时工具级失败结论（ToolFailed）不得按成功同 TTL
// 入缓存——一次瞬时工具故障不得污染健康面整个 TTL 窗口（oagentkit/mcpkit#211）。

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestToolFailedNotCachedWithFullTTL_Issue211(t *testing.T) {
	var calls atomic.Int64
	srv := server.NewMCPServer("flaky", "1.0.0", server.WithToolCapabilities(false))
	srv.AddTool(mcp.NewTool("flaky"), func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if calls.Add(1) == 1 {
			return mcp.NewToolResultError("transient failure"), nil
		}
		return mcp.NewToolResultText("recovered"), nil
	})
	cli := mustInProcessClient(t, srv)
	if _, err := cli.Initialize(context.Background(), mcp.InitializeRequest{
		Params: mcp.InitializeParams{ProtocolVersion: mcp.LATEST_PROTOCOL_VERSION,
			ClientInfo: mcp.Implementation{Name: "issue211", Version: "0.0.1"}},
	}); err != nil {
		t.Fatalf("Initialize 失败: %v", err)
	}
	defer func() { _ = cli.Close() }()

	sc := NewSelfchecker()
	ctx := context.Background()
	opts := SelfcheckOptions{Server: "srv", TTL: time.Minute, ProbeTools: true}

	first := sc.Check(ctx, cli, opts)
	if statusOf(first, "flaky") != ToolFailed {
		t.Fatalf("首次应为 ToolFailed，got %s", statusOf(first, "flaky"))
	}
	// 工具此刻已恢复，TTL 内复查必须现算（不得命中 ToolFailed 缓存）。
	second := sc.Check(ctx, cli, opts)
	if second.Cached {
		t.Fatal("BUG：工具级失败结论被按整 TTL 缓存（Cached=true）")
	}
	if got := statusOf(second, "flaky"); got != ToolOK {
		t.Fatalf("工具已恢复应报 ToolOK，got %s", got)
	}
}

func statusOf(res SelfcheckResult, tool string) ToolStatus {
	for _, tc := range res.Tools {
		if tc.Tool == tool {
			return tc.Status
		}
	}
	return ""
}
