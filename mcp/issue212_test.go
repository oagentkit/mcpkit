package mcp

// 回归测试：Pool 回调不在池锁内调用且 sync.Mutex 不可重入——回调内回查池
// API 不得确定性自死锁（oagentkit/mcpkit#212）。

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/oekit/concurrency/async"
)

func TestPoolCallbackReentrantNoDeadlock_Issue212(t *testing.T) {
	// 两个必失败的 server：拨号撞监听在已关闭端口上的地址（connection refused）。
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := l.Addr().String()
	if cerr := l.Close(); cerr != nil {
		t.Fatalf("close listener: %v", cerr)
	}

	pool := NewPool(
		ServerConfig{Name: "a", URL: "http://" + addr + "/mcp"},
		ServerConfig{Name: "b", URL: "http://" + addr + "/mcp"},
	)
	t.Cleanup(func() { _ = pool.Close(context.Background()) })

	var once sync.Once
	innerDone := make(chan struct{})
	pool.OnError = func(server string, e error) {
		once.Do(func() {
			// 回调内回查同池：装配另一个故障 server 的工具面。
			_, _ = pool.Tools(context.Background(), []ToolSpec{{Server: "b", AllowAll: true}})
			close(innerDone)
		})
	}

	outerDone := make(chan error, 1)
	async.GoSafe(func() {
		_, err := pool.Tools(context.Background(), []ToolSpec{{Server: "a", AllowAll: true}})
		outerDone <- err
	})

	timeout := time.After(5 * time.Second)
	select {
	case <-innerDone:
	case <-timeout:
		t.Fatal("BUG：回调内回查池 API 自死锁（5s 未返回）")
	}
	select {
	case <-outerDone:
	case <-timeout:
		t.Fatal("BUG：触发回调的 Tools 未返回（5s 超时）")
	}
}
