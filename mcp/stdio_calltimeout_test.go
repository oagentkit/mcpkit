package mcp

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// hungCallClient 挂死的 MCP 连接替身：CallTool 阻塞到 ctx 结束——stdio 挂死
// server 的形态（进程活着但不应答，调用永不返回）。
type hungCallClient struct {
	client.MCPClient
	closed      bool
	hadDeadline bool
}

func (c *hungCallClient) CallTool(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_, c.hadDeadline = ctx.Deadline()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (c *hungCallClient) Close() error {
	c.closed = true
	return nil
}

// TestStdioCallTimeoutFallback_Issue186 stdio 挂死兜底（oagentkit/mcpkit#186）：
// 无 deadline 的 ctx + 挂死 server ⇒ 调用按兜底预算返回（不永久阻塞），
// 在途登记释放 ⇒ 闲置回收能收掉这条连接（此前两者都不成立：调用挂死 +
// inFlight 挡死回收）。
func TestStdioCallTimeoutFallback_Issue186(t *testing.T) {
	p := NewPool()
	cli := &hungCallClient{}
	seedFake(p, "s", cli)

	cfg := ServerConfig{Name: "s", Command: []string{"noop"}, CallTimeout: 50 * time.Millisecond}
	entries := []toolEntry{{tool: mcp.Tool{Name: "t"}}}
	tools, err := p.assembleTools(cfg, ToolSpec{AllowAll: true}, cli, entries)
	if err != nil {
		t.Fatalf("assembleTools: %v", err)
	}
	if len(tools) != 1 {
		t.Fatalf("应装配 1 个工具：got %d", len(tools))
	}
	inv, ok := tools[0].(*invokableTool)
	if !ok {
		t.Fatalf("工具类型不符：%T", tools[0])
	}
	if inv.callTimeout != 50*time.Millisecond {
		t.Fatalf("兜底预算未注入工具：got %v", inv.callTimeout)
	}

	start := time.Now()
	_, err = inv.InvokableRun(context.Background(), "{}")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("挂死调用应报错")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("应报预算到期（deadline exceeded）：got %v", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("应按兜底预算返回，实际 %v", elapsed)
	}
	if !cli.hadDeadline {
		t.Fatal("调用 ctx 应带兜底 deadline")
	}
	// 在途登记释放 ⇒ 连接可被回收（挂死形态的另一半：此前 inFlight 挡死回收）
	var inFlight int
	setConn(p, "s", func(st *connState) {
		inFlight = st.inFlight
		st.lastUsed = time.Now().Add(-time.Hour)
	})
	if inFlight != 0 {
		t.Fatalf("在途应已释放：got %d", inFlight)
	}
	if n := p.ReapIdle(time.Minute); n != 1 {
		t.Fatalf("挂死连接应可被回收：got %d", n)
	}
}

// TestCallTimeoutScope_Issue186 预算的生效范围：仅 stdio（HTTP 侧兜底归传输层
// 的 RequestTimeout，本层不叠加 ⇒ HTTP 路径行为不变）。
func TestCallTimeoutScope_Issue186(t *testing.T) {
	httpCfg := ServerConfig{Name: "s", URL: "http://example.invalid/mcp"}
	if got := httpCfg.stdioCallTimeout(); got != 0 {
		t.Fatalf("HTTP 路径不应有本层预算：got %v", got)
	}
	stdio := ServerConfig{Name: "s", Command: []string{"noop"}}
	if got := stdio.stdioCallTimeout(); got != DefaultCallTimeout {
		t.Fatalf("stdio 缺省应取缺省预算：got %v", got)
	}
	stdio.CallTimeout = time.Minute
	if got := stdio.stdioCallTimeout(); got != time.Minute {
		t.Fatalf("显式值应保留：got %v", got)
	}
}
