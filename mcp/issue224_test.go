package mcp

import (
	"strings"
	"testing"
)

// TestUnwrapMCPTextResourceBlock #224 回归：type=resource 且 resource.text
// 携带文本的块必须取 resource.text（修复前只剩 no text payload 占位文案，
// 真实数据整块丢失且占位文案与事实不符）。
func TestUnwrapMCPTextResourceBlock(t *testing.T) {
	const issueEnvelope = `{"content":[{"type":"resource","resource":{"uri":"file:///notes/q4.txt","mimeType":"text/plain","text":"季度营收数据: 4.2 亿"}}]}`
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "issue 复现：resource.text 取回",
			in:   issueEnvelope,
			want: "季度营收数据: 4.2 亿",
		},
		{
			name: "image 块后跟 resource.text",
			in:   `{"content":[{"type":"image","data":"x"},{"type":"resource","resource":{"uri":"file:///a.md","text":"文件内容"}}]}`,
			want: "文件内容",
		},
		{
			name: "text 块优先保持既有优先级（resource 在前也取 text）",
			in:   `{"content":[{"type":"resource","resource":{"text":"R"}},{"type":"text","text":"T"}]}`,
			want: "T",
		},
		{
			name: "resource 无 text（blob）仍走占位",
			in:   `{"content":[{"type":"resource","resource":{"uri":"file:///a.bin","blob":"AAAA"}}]}`,
			want: "[mcp tool result: 1 content block(s), no text payload]",
		},
		{
			name: "resource 无 text 时回落 structuredContent",
			in:   `{"content":[{"type":"resource","resource":{"uri":"file:///a.bin","blob":"AAAA"}}],"structuredContent":{"ok":true}}`,
			want: `{"ok":true}`,
		},
		{
			name: "resource.text 空串不算文本",
			in:   `{"content":[{"type":"resource","resource":{"text":""}},{"type":"resource","resource":{"text":"有效"}}]}`,
			want: "有效",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := UnwrapMCPText(tc.in); got != tc.want {
				t.Fatalf("UnwrapMCPText(%s) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// TestObservationFromPayloadResourceBlock #224 同源校验：错误路径
// observationFromPayload 共用 envelopeTextOf，同样取 resource.text。
func TestObservationFromPayloadResourceBlock(t *testing.T) {
	payload := `{"content":[{"type":"resource","resource":{"uri":"file:///notes/q4.txt","text":"季度营收数据: 4.2 亿"}}],"isError":true}`
	got := observationFromPayload([]byte(payload))
	if !strings.Contains(got, "季度营收数据: 4.2 亿") {
		t.Fatalf("错误路径观察应取 resource.text，实得 %q", got)
	}
	if strings.Contains(got, "no text payload") {
		t.Fatalf("占位文案不应出现（明明有文本 payload）: %q", got)
	}
}
