package mcp

// 回归（oagentkit/mcpkit#235）：MCP 2026-07-28 新协议保留码 -32020/-32021/-32022
// 经 mcp-go 官方转换路径（JSONRPCErrorDetails.AsError）落到三个结构化错误类型，
// 此前不属于 ClassifyError 认的七个哨兵 ⇒ 出口 error 链全部落 KindUnknown，与
// ClassifyRPCCode 对同一 wire 事实的 protocol 判定互相矛盾。三码均须归 KindProtocol，
// 且分类锚在结构化类型/错误码上、不随 Message 文案漂移。

import (
	"fmt"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestClassifyNewProtocolCodes_Issue235(t *testing.T) {
	cases := []struct {
		name     string
		code     int
		message  string
		isTyped  func(error) bool
		typeName string
	}{
		{
			name:     "HeaderMismatch(-32020)",
			code:     mcp.HEADER_MISMATCH,
			message:  "connection refused while validating protocol header",
			isTyped:  mcp.IsHeaderMismatch,
			typeName: "mcp.HeaderMismatchError",
		},
		{
			name:     "MissingRequiredClientCapability(-32021)",
			code:     mcp.MISSING_REQUIRED_CLIENT_CAPABILITY,
			message:  "tool not found but capability is missing",
			isTyped:  mcp.IsMissingRequiredClientCapability,
			typeName: "mcp.MissingRequiredClientCapabilityError",
		},
		{
			name:     "UnsupportedProtocolVersion(-32022)",
			code:     mcp.UNSUPPORTED_PROTOCOL_VERSION,
			message:  "invalid params please downgrade",
			isTyped:  mcp.IsUnsupportedProtocolVersion,
			typeName: "mcp.UnsupportedProtocolVersionError",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// 走 mcp-go 官方转换路径构造真实出口错误（探针同款）。
			wireErr := (&mcp.JSONRPCErrorDetails{Code: tc.code, Message: tc.message}).AsError()
			if wireErr == nil {
				t.Fatalf("AsError(%d) 返回 nil", tc.code)
			}
			if !tc.isTyped(wireErr) {
				t.Fatalf("AsError(%d) 应产出结构化 %s，实际 %T: %v", tc.code, tc.typeName, wireErr, wireErr)
			}
			// InvokableRun 出口同款包装（%w 保链）。
			exported := fmt.Errorf("failed to call mcp tool: %w", wireErr)

			if got := ClassifyError(exported); got != KindProtocol {
				t.Fatalf("ClassifyError(出口 error) = %s，期望 %s（%s）", got, KindProtocol, tc.typeName)
			}
			if got := KindOf(Classify(exported)); got != KindProtocol {
				t.Fatalf("KindOf(Classify(出口 error)) = %s，期望 %s", got, KindProtocol)
			}
			// 同一 wire 事实走错误码入口须同口径（两入口不得互相矛盾）。
			if got := ClassifyRPCCode(tc.code); got != KindProtocol {
				t.Fatalf("ClassifyRPCCode(%d) = %s，期望 %s（双入口矛盾）", tc.code, got, KindProtocol)
			}
		})
	}
}
