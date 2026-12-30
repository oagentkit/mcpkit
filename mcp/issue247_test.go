package mcp

// 回归（oagentkit/mcpkit#247）：#233 修复的残余——生产路径的 tools/list 走
// Pool.Tools → catalogFor → listTools（列举预算取 ServerConfig.Timeout），
// 预算到期时 catalogFor 把失败判成「连接死亡」并同步 evict（关闭 transport、
// 终止 stdio 子进程），与 sharedIDTransport 里异步 best-effort 的
// notifications/cancelled 发送形成竞态——通知总输给 Close，stdio server 收不到
// 规范 MUST 的取消通知。本用例走 Pool.Tools 全链路（不是包装器层），断言假
// stdio server 日志收到 requestId == wire id 的 notifications/cancelled。

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestPoolToolsListBudgetCancellation_Issue247 列举预算到期路径必须送达
// notifications/cancelled（引用 server 实际见过的 tools/list wire id）。
// 多轮复跑覆盖调度抖动：旧实现每轮都在 Close 竞态里丢通知。
func TestPoolToolsListBudgetCancellation_Issue247(t *testing.T) {
	testBin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const attempts = 3
	for attempt := 1; attempt <= attempts; attempt++ {
		t.Run(fmt.Sprintf("attempt-%d", attempt), func(t *testing.T) {
			logPath := filepath.Join(t.TempDir(), fmt.Sprintf("issue247-list-%d.log", attempt))
			p := NewPool(ServerConfig{
				Name: "srv",
				// Timeout 兼作建连与目录列举预算：helper 秒答 initialize，
				// tools/list 挂死不应答 ⇒ 预算在列举阶段到期。
				Timeout: 400 * time.Millisecond,
				Env: []string{
					issue233HelperEnv + "=1",
					issue233LogEnv + "=" + logPath,
					issue233HangEnv + "=list",
				},
				Command: []string{testBin, "-test.run=TestIssue233CancelHelperEntry", "-test.v=false"},
			})
			defer func() { _ = p.Close(context.Background()) }()

			res, err := p.Tools(context.Background(), []ToolSpec{{Server: "srv", AllowAll: true}})
			if err == nil && res.Failed["srv"] == nil {
				t.Fatalf("挂死 tools/list 应按预算超时失败，实际 res=%+v err=%v", res, err)
			}
			waitIssue233Cancellation(t, logPath, "tools/list")
		})
	}
}
