package mcp

// 回归（oagentkit/mcpkit#248）：MCP 保留码 -32042（URL_ELICITATION_REQUIRED）经
// mcp-go 官方转换路径（JSONRPCErrorDetails.AsError）产出结构化
// URLElicitationRequiredError，此前不在 ClassifyError 清单内 ⇒ 出口 error 链落
// KindUnknown，而 ClassifyRPCCode(-32042) 走 default 归 KindProtocol——同一 wire
// 事实两个入口分类互相矛盾（#235 同不变式的第四个结构化类型漏网）。修后两入口
// 同口径归 KindProtocol，分类锚结构化类型、不随 Message 文案漂移。

import (
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestClassifyURLElicitationRequired_Issue248(t *testing.T) {
	const code = -32042
	cases := []struct {
		name    string
		message string
		data    any
	}{
		{
			name:    "无 elicitations data",
			message: "url elicitation required",
		},
		{
			name:    "data 携带 elicitations",
			message: "connection refused while awaiting url elicitation",
			data: map[string]any{
				"elicitations": []map[string]any{
					{
						"message": "authorize this request",
						"url":     "https://example.test/auth",
					},
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			details := &mcp.JSONRPCErrorDetails{Code: code, Message: tc.message, Data: tc.data}
			wireErr := details.AsError()
			if wireErr == nil {
				t.Fatalf("AsError(%d) 返回 nil", code)
			}
			if _, ok := wireErr.(mcp.URLElicitationRequiredError); !ok {
				t.Fatalf("AsError(%d) 应产出结构化 mcp.URLElicitationRequiredError，实际 %T: %v", code, wireErr, wireErr)
			}
			// InvokableRun 出口同款包装（%w 保链）。
			exported := fmt.Errorf("failed to call mcp tool: %w", wireErr)

			if got := ClassifyError(exported); got != KindProtocol {
				t.Fatalf("ClassifyError(出口 error) = %s，期望 %s（URLElicitationRequiredError）", got, KindProtocol)
			}
			if got := KindOf(Classify(exported)); got != KindProtocol {
				t.Fatalf("KindOf(Classify(出口 error)) = %s，期望 %s", got, KindProtocol)
			}
			// 同一 wire 事实走错误码入口须同口径（两入口不得互相矛盾）。
			if got := ClassifyRPCCode(code); got != KindProtocol {
				t.Fatalf("ClassifyRPCCode(%d) = %s，期望 %s（双入口矛盾）", code, got, KindProtocol)
			}
		})
	}
}
