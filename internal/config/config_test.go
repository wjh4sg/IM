package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("IM_ADDR", "")
	t.Setenv("IM_HISTORY_LIMIT", "")
	t.Setenv("IM_SHUTDOWN_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Addr != defaultAddr {
		t.Fatalf("expected default addr %q, got %q", defaultAddr, cfg.Addr)
	}
	if cfg.HistoryLimit != defaultHistoryLimit {
		t.Fatalf("expected history limit %d, got %d", defaultHistoryLimit, cfg.HistoryLimit)
	}
	if cfg.ShutdownTimeout != defaultShutdownTimeout {
		t.Fatalf("expected shutdown timeout %s, got %s", defaultShutdownTimeout, cfg.ShutdownTimeout)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("IM_ADDR", "127.0.0.1:18080")
	t.Setenv("IM_HISTORY_LIMIT", "99")
	t.Setenv("IM_SHUTDOWN_TIMEOUT", "9s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Addr != "127.0.0.1:18080" {
		t.Fatalf("unexpected addr: %q", cfg.Addr)
	}
	if cfg.HistoryLimit != 99 {
		t.Fatalf("unexpected history limit: %d", cfg.HistoryLimit)
	}
	if cfg.ShutdownTimeout != 9*time.Second {
		t.Fatalf("unexpected shutdown timeout: %s", cfg.ShutdownTimeout)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Setenv("IM_HISTORY_LIMIT", "0")
	if _, err := Load(); err == nil {
		t.Fatalf("expected error for invalid history limit")
	}

	t.Setenv("IM_HISTORY_LIMIT", "")
	t.Setenv("IM_SHUTDOWN_TIMEOUT", "not-a-duration")
	if _, err := Load(); err == nil {
		t.Fatalf("expected error for invalid shutdown timeout")
	}
}
