package mcp

// 回归测试：selfcheckCacheKey 的不可序列化退化分支（oagentkit/mcpkit#208）。
//
// 此前 json.Marshal 失败时退化键只含 server + "<unserializable>" +
// ProbeTools/Initialize，Expected 与 ProbeArgs 内容完全塌缩成常量：不同声明面
// 的调用方命中同一条缓存并带 Cached=true 背书（#109/#113 同题回归）。修法：
// 声明面不可序列化即不产生可共享的键（不读也不写 TTL 缓存），每次现算。

import (
	"context"
	"testing"
	"time"
)

func TestSelfcheckCacheKeyUnserializableDoesNotCollide_Issue208(t *testing.T) {
	cli := &scriptedClient{tools: []string{"a"}}
	sc := NewSelfchecker()
	ctx := context.Background()

	// 调用方 A：Expected={a,ghost}，ProbeArgs 含不可序列化值（func）。
	first := sc.Check(ctx, cli, SelfcheckOptions{
		Server:    "srv",
		TTL:       time.Minute,
		Expected:  NewCatalog("srv", []string{"a", "ghost"}),
		ProbeArgs: map[string]any{"x": func() {}},
	})
	if first.Cached {
		t.Fatalf("首次不应命中缓存: Cached=%v", first.Cached)
	}
	hasGhost := false
	for _, tc := range first.Tools {
		if tc.Tool == "ghost" {
			hasGhost = true
		}
	}
	if !hasGhost {
		t.Fatalf("A 的 Expected 应派生 ghost 缺失条目, got %+v", first.Tools)
	}

	// 调用方 B：Expected 为空，ProbeArgs 同样不可序列化但内容不同。
	second := sc.Check(ctx, cli, SelfcheckOptions{
		Server:    "srv",
		TTL:       time.Minute,
		Expected:  NewCatalog("srv", nil),
		ProbeArgs: map[string]any{"y": make(chan int)},
	})
	if second.Cached {
		t.Fatal("BUG：声明面不可序列化的不同调用方不得共享缓存（Cached=true）")
	}
	for _, tc := range second.Tools {
		if tc.Tool == "ghost" {
			t.Fatalf("BUG：B（Expected 空）拿到 A 的派生结论——工具清单含 ghost 状态=%s", tc.Status)
		}
	}
}
