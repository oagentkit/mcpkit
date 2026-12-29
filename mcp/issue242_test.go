package mcp

// 回归（oagentkit/mcpkit#242）：池已关闭六个拒绝出口（pool.go 4 处 + catalog.go 2 处）
// 统一返回包级导出哨兵 ErrPoolClosed——此前各出口现造 errors.New 同文本实例，
// errors.Is 不可判定（按包契约「链上事实分类」无法识别终态）。

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

// closingOnListClient ListTools 返回前执行 onList（把池置为已关闭）。
type closingOnListClient struct {
	client.MCPClient
	onList func()
}

func (c *closingOnListClient) ListTools(context.Context, mcp.ListToolsRequest) (*mcp.ListToolsResult, error) {
	if c.onList != nil {
		c.onList()
	}
	return &mcp.ListToolsResult{Tools: []mcp.Tool{{Name: "x"}}}, nil
}

// TestErrPoolClosedSentinel_Issue242 导出哨兵存在且文本逐字保持。
func TestErrPoolClosedSentinel_Issue242(t *testing.T) {
	if ErrPoolClosed == nil {
		t.Fatal("ErrPoolClosed 哨兵不得为 nil")
	}
	if got := ErrPoolClosed.Error(); got != "mcp: 池已关闭" {
		t.Fatalf("ErrPoolClosed 文案应保持逐字不变，得到 %q", got)
	}
}

// TestPoolClosedPublicExits_Issue242 Close 后 Tools/Tool 出口 errors.Is 可判终态，
// 且多次调用返回同一哨兵实例（而非同文本新实例）。
func TestPoolClosedPublicExits_Issue242(t *testing.T) {
	p := NewPool(ServerConfig{Name: "s1", Command: []string{"true"}})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := p.Close(ctx); err != nil {
		t.Fatalf("Close 失败: %v", err)
	}
	res1, err := p.Tools(ctx, []ToolSpec{{Server: "s1", AllowAll: true}})
	if err != nil {
		t.Fatalf("server 级失败应容忍进 Failed: %v", err)
	}
	f1 := res1.Failed["s1"]
	if !errors.Is(f1, ErrPoolClosed) {
		t.Fatalf("Tools 出口应 errors.Is(ErrPoolClosed): %v", f1)
	}
	res2, err := p.Tools(ctx, []ToolSpec{{Server: "s1", AllowAll: true}})
	if err != nil {
		t.Fatalf("server 级失败应容忍进 Failed: %v", err)
	}
	if f2 := res2.Failed["s1"]; f1 != f2 {
		t.Fatalf("两次调用应返回同一哨兵实例: %p != %p (%v / %v)", f1, f2, f1, f2)
	}
	_, terr := p.Tool(ctx, "s1", "x")
	if !errors.Is(terr, ErrPoolClosed) {
		t.Fatalf("Tool 出口应 errors.Is(ErrPoolClosed): %v", terr)
	}
	if !strings.Contains(terr.Error(), "mcp: 池已关闭") {
		t.Fatalf("Tool 出口文案应保留池已关闭: %v", terr)
	}
}

// TestPoolClosedSixExitsSentinel_Issue242 白盒钉住六个拒绝出口逐一 errors.Is 为真。
func TestPoolClosedSixExitsSentinel_Issue242(t *testing.T) {
	ctx := context.Background()

	t.Run("client", func(t *testing.T) {
		p := NewPool()
		if err := p.Close(ctx); err != nil {
			t.Fatalf("Close: %v", err)
		}
		_, err := p.client(ctx, ServerConfig{Name: "s1"})
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("client 关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
	})

	t.Run("connForDial", func(t *testing.T) {
		p := NewPool()
		if err := p.Close(ctx); err != nil {
			t.Fatalf("Close: %v", err)
		}
		_, err := p.connForDial("s1")
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("connForDial 关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
	})

	t.Run("registerConn-first-check", func(t *testing.T) {
		p := NewPool()
		if err := p.Close(ctx); err != nil {
			t.Fatalf("Close: %v", err)
		}
		cli := &fakeClient{}
		_, err := p.registerConn("s1", &connState{}, cli, nil, "")
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("registerConn 首检关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
		if !cli.closed {
			t.Fatal("registerConn 首检关闭出口应关闭传入连接")
		}
	})

	t.Run("registerConn-second-check", func(t *testing.T) {
		p := NewPool()
		p.mu.Lock()
		st := p.connLocked("s1")
		p.mu.Unlock()

		st.mu.Lock() // 卡住 registerConn 的写入段，制造「首检通过后池被关闭」窗口
		type result struct {
			err error
		}
		done := make(chan result, 1)
		cli := &fakeClient{}
		go func() {
			_, err := p.registerConn("s1", st, cli, nil, "")
			done <- result{err: err}
		}()
		// st.mu 由测试持有：goroutine 通过首检（p.mu 无竞争，首检必读
		// open）后阻塞在 st.mu.Lock；等它到位再置 closed——确保首检读 open、
		// 二检读 closed。
		time.Sleep(50 * time.Millisecond)
		select {
		case r := <-done:
			st.mu.Unlock()
			t.Fatalf("registerConn 在 st.mu 受持期间不应返回: %v", r.err)
		default:
		}
		p.mu.Lock()
		p.closed = true
		p.mu.Unlock()
		st.mu.Unlock()

		var err error
		select {
		case r := <-done:
			err = r.err
		case <-time.After(2 * time.Second):
			t.Fatal("registerConn 未返回")
		}
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("registerConn 二检关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
		if !cli.closed {
			t.Fatal("registerConn 二检关闭出口应回收已写入连接")
		}
	})

	t.Run("catalogFor-conn-nil", func(t *testing.T) {
		p := NewPool(ServerConfig{Name: "s1", URL: "http://seed.invalid/mcp"})
		if err := p.Close(ctx); err != nil {
			t.Fatalf("Close: %v", err)
		}
		_, err := p.catalogFor(ctx, ServerConfig{Name: "s1"}, &fakeClient{})
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("catalogFor 连接缺失关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
	})

	t.Run("catalogFor-post-list", func(t *testing.T) {
		p := NewPool(ServerConfig{Name: "s1", URL: "http://seed.invalid/mcp"})
		cli := &closingOnListClient{onList: func() {
			p.mu.Lock()
			p.closed = true
			p.mu.Unlock()
		}}
		_, err := p.catalogFor(ctx, ServerConfig{Name: "s1"}, cli)
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatalf("catalogFor 列举后关闭出口应 errors.Is(ErrPoolClosed): %v", err)
		}
	})
}
