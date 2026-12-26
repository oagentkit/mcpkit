package mcp

// 回归测试：工具入参非法 JSON 在客户端本地确诊为 KindInvalidArgs，请求不出
// 进程，文案点明 args 入参（oagentkit/mcpkit#213）。

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestInvokableRunInvalidArgsJSON_Issue213(t *testing.T) {
	cli := &scriptedClient{}
	tool := &invokableTool{
		cli:      cli,
		info:     &schema.ToolInfo{Name: "echo"},
		wireName: "echo",
	}
	_, err := tool.InvokableRun(context.Background(), "{not-json")
	if err == nil {
		t.Fatal("非法 JSON 入参应返回错误")
	}
	if got := KindOf(err); got != KindInvalidArgs {
		t.Fatalf("非法 JSON 入参应归 KindInvalidArgs，got %s（err=%v）", got, err)
	}
	if !strings.Contains(err.Error(), "args") {
		t.Fatalf("错误文案应点明 args 入参问题，got: %v", err)
	}
	if cli.callCount != 0 {
		t.Fatalf("非法入参请求不应发出，CallTool 调用次数=%d", cli.callCount)
	}
}
