package main

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"go-im/internal/config"
)

func TestServeShutsDownWhenContextIsCanceled(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听测试端口失败：%v", err)
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, listener, config.Config{
			HistoryLimit:    50,
			ShutdownTimeout: 2 * time.Second,
		})
	}()

	healthURL := "http://" + listener.Addr().String() + "/healthz"
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(healthURL)
		if err == nil {
			_ = resp.Body.Close()
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("期望 serve 正常退出，实际得到 %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("等待优雅停机超时")
	}
}
