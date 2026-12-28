package mcp

// 回归（oagentkit/mcpkit#233）：stdio 连接经 mcpkit 建连后取消语义整体失效——
// sharedIDTransport 不可把 stdio 冒充成 HTTPConnection（mcp-go cancelRequest 会因
// 类型断言命中而跳过 notifications/cancelled）；raw tools/list 通道超时同样必须
// 向 server 发 notifications/cancelled，且 params.requestId 引用经改号后的 wire id
//（不是调用方原始 ID）。端到端断言：假 stdio server 实际收到的 request id 与随后
// 收到的 notifications/cancelled requestId 相等。

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client/transport"
)

const (
	issue233HelperEnv = "MCPKIT_ISSUE233_HELPER"
	issue233LogEnv    = "MCPKIT_ISSUE233_LOG"
	issue233HangEnv   = "MCPKIT_ISSUE233_HANG"
)

func issue233Log(path, line string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(line + "\n")
	_ = f.Close()
}

// issue233Helper 脚本化假 stdio server：
//   - server/discover → method not found（逼 client 走 legacy initialize 握手）；
//   - initialize → 立即应答（回显请求协议版本）；
//   - MCPKIT_ISSUE233_HANG=call 时 tools/call 挂住不应答；=list 时 tools/list
//     挂住不应答（继续读 stdin 才能收到随后的 notifications/cancelled）；
//   - 每个收到的请求与取消通知追加写入 MCPKIT_ISSUE233_LOG（req <method> <id>
//     / cancel <requestId>）供测试核对 wire id。
func issue233Helper(t *testing.T) {
	t.Helper()
	logPath := os.Getenv(issue233LogEnv)
	hang := os.Getenv(issue233HangEnv)
	if logPath == "" {
		t.Fatal("issue233 helper 缺 MCPKIT_ISSUE233_LOG")
	}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	out := bufio.NewWriter(os.Stdout)
	respond := func(id json.RawMessage, payload string) {
		_, _ = fmt.Fprintf(out, "{\"jsonrpc\":\"2.0\",\"id\":%s,%s}\n", id, payload)
		_ = out.Flush()
	}
	for sc.Scan() {
		var msg struct {
			ID     *json.RawMessage `json:"id"`
			Method string           `json:"method"`
			Params json.RawMessage  `json:"params"`
		}
		if json.Unmarshal(sc.Bytes(), &msg) != nil {
			continue
		}
		if msg.ID == nil {
			if msg.Method == "notifications/cancelled" {
				var p struct {
					RequestID json.RawMessage `json:"requestId"`
				}
				if json.Unmarshal(msg.Params, &p) == nil {
					issue233Log(logPath, "cancel "+strings.TrimSpace(string(p.RequestID)))
				}
			}
			continue
		}
		idText := strings.TrimSpace(string(*msg.ID))
		issue233Log(logPath, "req "+msg.Method+" "+idText)
		switch msg.Method {
		case "server/discover":
			respond(*msg.ID, `"error":{"code":-32601,"message":"method not found"}`)
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(msg.Params, &p)
			if p.ProtocolVersion == "" {
				p.ProtocolVersion = "2025-11-25"
			}
			respond(*msg.ID, fmt.Sprintf(`"result":{"protocolVersion":%q,"capabilities":{},"serverInfo":{"name":"issue233","version":"1.0"}}`, p.ProtocolVersion))
		case "tools/list":
			if hang == "list" {
				continue
			}
			respond(*msg.ID, `"result":{"tools":[{"name":"hang","description":"issue233","inputSchema":{"type":"object","properties":{}}}]}`)
		case "tools/call":
			if hang == "call" {
				continue
			}
			respond(*msg.ID, `"result":{"content":[{"type":"text","text":"CALL-OK"}],"isError":false}`)
		default:
			respond(*msg.ID, `"error":{"code":-32601,"message":"method not found"}`)
		}
	}
}

// TestIssue233CancelHelperEntry 测试二进制内的假 stdio server 入口（仅以 env 标记拉起）。
func TestIssue233CancelHelperEntry(t *testing.T) {
	if os.Getenv(issue233HelperEnv) != "1" {
		t.Skip("helper：仅由 issue233 测试以 env 标记拉起")
	}
	issue233Helper(t)
}

// waitIssue233Cancellation 轮询日志直到见到 req <method> <id> 且有 cancel <同 id>。
// 防回归语义：requestId 必须是 server 实际见过的 wire id；发调用方原始 ID 或
// 完全不发取消都会在这里失败。
func waitIssue233Cancellation(t *testing.T, logPath, method string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(logPath)
		if err == nil {
			var reqID string
			var cancels []string
			for _, line := range strings.Split(string(data), "\n") {
				fields := strings.Fields(line)
				switch {
				case len(fields) == 3 && fields[0] == "req" && fields[1] == method:
					reqID = fields[2]
				case len(fields) == 2 && fields[0] == "cancel":
					cancels = append(cancels, fields[1])
				}
			}
			if reqID != "" {
				for _, c := range cancels {
					if c == reqID {
						return
					}
				}
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	data, _ := os.ReadFile(logPath)
	t.Fatalf("%s 未收到匹配 wire id 的 notifications/cancelled（日志: %q）", method, string(data))
}

// TestStdioCallCancellationSendsWireID_Issue233 场景 A：stdio 经 Pool + typed
// tools/call，调用被 CallTimeout 取消——server 必须收到 notifications/cancelled，
// 且 requestId = server 实际收到的 tools/call wire id。
func TestStdioCallCancellationSendsWireID_Issue233(t *testing.T) {
	testBin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "issue233-call.log")
	p := NewPool(ServerConfig{
		Name:        "srv",
		Timeout:     10 * time.Second,
		CallTimeout: 250 * time.Millisecond,
		Env: []string{
			issue233HelperEnv + "=1",
			issue233LogEnv + "=" + logPath,
			issue233HangEnv + "=call",
		},
		Command: []string{testBin, "-test.run=TestIssue233CancelHelperEntry", "-test.v=false"},
	})
	defer func() { _ = p.Close(context.Background()) }()

	res, err := p.Tools(context.Background(), []ToolSpec{{Server: "srv", AllowAll: true}})
	if err != nil {
		t.Fatalf("首装失败: %v", err)
	}
	if len(res.Tools) != 1 || len(res.Failed) != 0 {
		t.Fatalf("首装目录异常: tools=%d failed=%v", len(res.Tools), res.Failed)
	}
	inv, ok := res.Tools[0].(tool.InvokableTool)
	if !ok {
		t.Fatalf("工具应为 InvokableTool，实际 %T", res.Tools[0])
	}
	if _, callErr := inv.InvokableRun(context.Background(), "{}"); callErr == nil {
		t.Fatal("挂死 tools/call 应按 CallTimeout 报错")
	} else if !errors.Is(callErr, context.DeadlineExceeded) {
		t.Fatalf("挂死调用应报 deadline exceeded，实际: %v", callErr)
	}
	waitIssue233Cancellation(t, logPath, "tools/call")
}

// TestRawToolsListTimeoutSendsCancellation_Issue233 场景 B：原始目录通道
// tools/list 超时——server 必须收到 notifications/cancelled（此前 raw 通道直接
// tr.SendRequest，完全绕过取消机制），且 stdio 包装器不得冒充 HTTPConnection。
func TestRawToolsListTimeoutSendsCancellation_Issue233(t *testing.T) {
	testBin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(t.TempDir(), "issue233-list.log")
	cfg := ServerConfig{
		Name:    "srv",
		Timeout: 10 * time.Second,
		Env: []string{
			issue233HelperEnv + "=1",
			issue233LogEnv + "=" + logPath,
			issue233HangEnv + "=list",
		},
		Command: []string{testBin, "-test.run=TestIssue233CancelHelperEntry", "-test.v=false"},
	}
	cli, tr, err := dialStdio(context.Background(), cfg)
	if err != nil {
		t.Fatalf("dialStdio: %v", err)
	}
	defer func() { _ = cli.Close() }()

	// stdio 连接不得被包装器冒充成 HTTPConnection（cancelRequest 判据）。
	if _, ok := tr.(transport.HTTPConnection); ok {
		t.Fatal("stdio 包装器实现了 HTTPConnection（mcp-go cancelRequest 会跳过 notifications/cancelled）")
	}
	if starter, ok := cli.(interface{ Start(context.Context) error }); ok {
		if serr := starter.Start(context.Background()); serr != nil {
			t.Fatalf("client.Start: %v", serr)
		}
	}
	_, protoVersion, err := initializeClient(context.Background(), cli, nil, nil)
	if err != nil {
		t.Fatalf("initializeClient: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	if _, err := fetchRawToolsList(ctx, tr, protoVersion); err == nil {
		t.Fatal("挂死 raw tools/list 应超时报错")
	} else if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("raw tools/list 应报 deadline exceeded，实际: %v", err)
	}
	waitIssue233Cancellation(t, logPath, "tools/list")
}
