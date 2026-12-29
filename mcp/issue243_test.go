package mcp

// 回归（oagentkit/mcpkit#243）：装配/激活路径的 panic 收编不得用 %v 拍平
// error 型 panic——panic 携带的业务哨兵须能经 errors.Is/As 穿透到 Failed 与
// 披露判决 Err 出口（与 toolgate #225/#226 同款收口）。

import (
	"context"
	"errors"
	"testing"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/oekit/concurrency/async"
)

// panickingListClient ListTools 直接以预设值 panic（模拟装配期 panic）。
type panickingListClient struct {
	client.MCPClient
	panicVal any
}

func (c *panickingListClient) ListTools(context.Context, mcp.ListToolsRequest) (*mcp.ListToolsResult, error) {
	panic(c.panicVal)
}

// TestToolsAssemblyPanicPreservesErrorIdentity_Issue243 装配 panic 抛出的 error
// 哨兵在 Failed 与 Tool 出口须 errors.Is 可达，且 *async.PanicError 载体保留。
func TestToolsAssemblyPanicPreservesErrorIdentity_Issue243(t *testing.T) {
	sentinel := errors.New("net: connection reset by server")
	p := NewPool()
	seedFake(p, "s1", &panickingListClient{panicVal: sentinel})
	setCfg(p, "s1", ServerConfig{Name: "s1", URL: "http://seed.invalid/mcp"})

	res, err := p.Tools(context.Background(), []ToolSpec{{Server: "s1", AllowAll: true}})
	if err != nil {
		t.Fatalf("server 级失败应容忍进 Failed: %v", err)
	}
	ferr, ok := res.Failed["s1"]
	if !ok {
		t.Fatalf("Failed 缺 s1: %v", res.Failed)
	}
	if !errors.Is(ferr, sentinel) {
		t.Fatalf("Failed 出口应 errors.Is 到 panic 携带哨兵: %v", ferr)
	}
	var pe *async.PanicError
	if !errors.As(ferr, &pe) {
		t.Fatalf("Failed 出口应保留 *async.PanicError 载体: %T %v", ferr, ferr)
	}
	if _, terr := p.Tool(context.Background(), "s1", "x"); !errors.Is(terr, sentinel) {
		t.Fatalf("Tool 出口应 errors.Is 到 panic 携带哨兵: %v", terr)
	}
}

// TestDisclosureActivatorPanicPreservesErrorIdentity_Issue243 激活器 error 型
// panic 在披露判决 Err 出口须 errors.Is/As 穿透（不被 %v 拍平）。
func TestDisclosureActivatorPanicPreservesErrorIdentity_Issue243(t *testing.T) {
	sentinel := errors.New("ctx: activation canceled upstream")
	g := NewDisclosureGate(newGateCatalog(), nil,
		WithDisclosureActivator(func(context.Context, string) error {
			panic(sentinel)
		}))
	v := g.Check(context.Background(), "write")
	if !v.Retryable() || v.Activated {
		t.Fatalf("激活器 panic 应保持可重试且未激活: %+v", v)
	}
	if !errors.Is(v.Err, sentinel) {
		t.Fatalf("判决 Err 应 errors.Is 到 panic 携带哨兵: %v", v.Err)
	}
	var pe *async.PanicError
	if !errors.As(v.Err, &pe) {
		t.Fatalf("判决 Err 应保留 *async.PanicError 载体: %T %v", v.Err, v.Err)
	}
}
