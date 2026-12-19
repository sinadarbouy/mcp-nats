package common

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sinadarbouy/mcp-nats/internal/logger"
)

func TestMain(m *testing.M) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	os.Exit(m.Run())
}

func TestParseWatchTimeout(t *testing.T) {
	t.Parallel()

	got, err := ParseWatchTimeout("")
	if err != nil {
		t.Fatalf("empty timeout: %v", err)
	}
	if got != DefaultWatchTimeout {
		t.Fatalf("empty timeout = %s, want %s", got, DefaultWatchTimeout)
	}

	got, err = ParseWatchTimeout("2s")
	if err != nil {
		t.Fatalf("2s timeout: %v", err)
	}
	if got != 2*time.Second {
		t.Fatalf("2s timeout = %s, want 2s", got)
	}

	if _, err := ParseWatchTimeout("nope"); err == nil {
		t.Fatal("expected invalid duration error")
	}
	if _, err := ParseWatchTimeout("0s"); err == nil {
		t.Fatal("expected non-positive timeout error")
	}
	if _, err := ParseWatchTimeout("2m"); err == nil {
		t.Fatal("expected max timeout error")
	}
}

func TestExecuteWatchReturnsAfterTimeout(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "nats")
	content := "#!/bin/sh\necho watch-event\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake nats: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	executor := NewAnonymousNATSExecutor("nats://127.0.0.1:4222")
	start := time.Now()
	output, err := executor.ExecuteWatch(context.Background(), 200*time.Millisecond, "kv", "watch", "bucket")
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("ExecuteWatch: %v", err)
	}
	if !strings.Contains(output, "watch-event") {
		t.Fatalf("output = %q, want watch-event", output)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("ExecuteWatch hung for %s", elapsed)
	}
}

func TestExecuteWatchEmptyOutputOnTimeout(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "nats")
	content := "#!/bin/sh\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake nats: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	executor := NewAnonymousNATSExecutor("nats://127.0.0.1:4222")
	output, err := executor.ExecuteWatch(context.Background(), 150*time.Millisecond, "object", "watch", "bucket")
	if err != nil {
		t.Fatalf("ExecuteWatch: %v", err)
	}
	if !strings.Contains(output, "No updates observed") {
		t.Fatalf("output = %q, want empty-watch message", output)
	}
}
