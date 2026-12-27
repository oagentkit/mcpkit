package mcp

// 回归：Selfchecker.Check 文档承诺 client == nil 走离线比对模式，但 probe 只判
// cli == nil——typed-nil client 绕过离线分支，cli.Ping 在 nil 接收者上 panic。

import (
	"context"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client"
)

type typedNilClient struct{ client.MCPClient }

func TestSelfcheckTypedNilClientOffline(t *testing.T) {
	var nc *typedNilClient
	sc := NewSelfchecker()
	res := sc.Check(context.Background(), nc, SelfcheckOptions{
		Server:   "s",
		Timeout:  time.Second,
		Expected: Catalog{Server: "s", Tools: []string{"ls"}},
	})
	if res.Reachable {
		t.Fatal("typed-nil client 应与 nil 同口径走离线模式，Reachable=false")
	}
	if res.Kind != KindUnreachable {
		t.Fatalf("离线模式 Kind 应为 %s，实得 %s", KindUnreachable, res.Kind)
	}
	if len(res.Tools) != 1 || res.Tools[0].Status != ToolUnreachable {
		t.Fatalf("离线模式声明工具应标 ToolUnreachable，实得 %+v", res.Tools)
	}
}
