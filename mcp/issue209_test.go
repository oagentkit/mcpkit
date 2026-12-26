package mcp

// 回归测试：streamable HTTP（legacy 协议代际）会话失效哨兵
// transport.ErrSessionTerminated 必须同时进入自愈判定与错误分类
// （oagentkit/mcpkit#209）。

import (
	"context"
	"fmt"
	"testing"

	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
)

func TestIsTransportDeadSessionTerminated_Issue209(t *testing.T) {
	err := fmt.Errorf("failed to call mcp tool: transport error: failed to send request: %w",
		transport.ErrSessionTerminated)
	if !isTransportDead(err) {
		t.Fatal("transport.ErrSessionTerminated 应判传输层死亡（可自愈）")
	}
}

func TestClassifyErrorSessionTerminatedUnreachable_Issue209(t *testing.T) {
	err := fmt.Errorf("failed to call mcp tool: %w", transport.ErrSessionTerminated)
	if got := ClassifyError(err); got != KindUnreachable {
		t.Fatalf("ErrSessionTerminated 应归 KindUnreachable，got %s", got)
	}
	if got := KindOf(Classify(err)); got != KindUnreachable {
		t.Fatalf("Classify 后 KindOf 应保持 KindUnreachable，got %s", got)
	}
}

func TestSelfHealRetriesSessionTerminated_Issue209(t *testing.T) {
	inner := &scriptedTool{name: "echo", calls: []error{
		fmt.Errorf("failed to call mcp tool: %w", transport.ErrSessionTerminated),
	}}
	fresh := &scriptedTool{name: "echo", calls: []error{nil}}
	redialed := false
	sut := &selfHealTool{name: "echo", inner: inner, redial: func(context.Context, client.MCPClient) (tool.InvokableTool, error) {
		redialed = true
		return fresh, nil
	}}
	out, err := sut.InvokableRun(context.Background(), "{}")
	if err != nil {
		t.Fatalf("会话失效应触发自愈重试成功: %v", err)
	}
	if !redialed || out != "ok" {
		t.Fatalf("应重连并重试成功: redialed=%v out=%q", redialed, out)
	}
}
