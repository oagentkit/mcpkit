package main

// 回归测试：CLI --timeout 0/负值按库层口径回落默认超时预算，不得构造即过期把
// 健康 server 误报成 down（oagentkit/mcpkit#210）。

import (
	"context"
	"net/http/httptest"
	"testing"

	mgmcp "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func TestCLINonPositiveTimeoutFallsBackToDefault_Issue210(t *testing.T) {
	s := server.NewMCPServer("probe", "1.0.0", server.WithToolCapabilities(false))
	s.AddTool(mgmcp.NewTool("a", mgmcp.WithDescription("ok tool")),
		func(context.Context, mgmcp.CallToolRequest) (*mgmcp.CallToolResult, error) {
			return mgmcp.NewToolResultText("ok"), nil
		})
	ts := httptest.NewServer(server.NewStreamableHTTPServer(s))
	defer ts.Close()

	for _, to := range []string{"0s", "-5s"} {
		code := runSelfcheck([]string{"--url", ts.URL, "--server", "probe", "--timeout", to, "--json"})
		if code != 0 {
			t.Fatalf("--timeout %s 应回落默认预算并判 healthy（exit 0），got %d", to, code)
		}
	}
}
