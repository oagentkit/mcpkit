package mcp

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/client"
)

type typedNilTokenStore struct{ client.TokenStore }

// ServerConfig.OAuth.TokenStore 为 typed-nil（接口非 nil、持有 nil 指针）时
// dialHTTP 必须在构造期报缺 TokenStore，不得放行到 transport 取 token 时 panic。
func TestDialHTTPRejectsTypedNilTokenStore(t *testing.T) {
	var ts *typedNilTokenStore
	p := NewPool()
	_, _, err := p.dialHTTP(context.Background(), ServerConfig{
		Name: "typed-nil-oauth",
		URL:  "http://127.0.0.1:1/mcp",
		OAuth: &OAuthClientConfig{
			TokenStore: ts,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "TokenStore") {
		t.Fatalf("typed-nil TokenStore 应报缺 TokenStore，实得 %v", err)
	}
}
