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

func TestExecuteWatchReturnsCLIError(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "nats")
	content := "#!/bin/sh\necho bucket not found >&2\nexit 1\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake nats: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	executor := NewAnonymousNATSExecutor("nats://127.0.0.1:4222")
	_, err := executor.ExecuteWatch(context.Background(), time.Second, "kv", "watch", "missing")
	if err == nil {
		t.Fatal("expected CLI error")
	}
}

func TestExecuteWatchHonorsParentCancel(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "nats")
	content := "#!/bin/sh\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatalf("write fake nats: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	executor := NewAnonymousNATSExecutor("nats://127.0.0.1:4222")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := executor.ExecuteWatch(ctx, time.Second, "kv", "watch", "bucket")
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}

func TestExecuteWatchRejectsInvalidTimeout(t *testing.T) {
	executor := NewAnonymousNATSExecutor("nats://127.0.0.1:4222")
	if _, err := executor.ExecuteWatch(context.Background(), 0, "kv", "watch", "bucket"); err == nil {
		t.Fatal("expected non-positive timeout error")
	}
	if _, err := executor.ExecuteWatch(context.Background(), 2*time.Minute, "kv", "watch", "bucket"); err == nil {
		t.Fatal("expected max timeout error")
	}
}

func TestRedactNATSArgs(t *testing.T) {
	t.Parallel()

	got := redactNATSArgs([]string{"-s", "nats://localhost:4222", "--user", "mcp", "--password", "secret", "kv", "ls"})
	if strings.Contains(got, "secret") {
		t.Fatalf("password leaked in %q", got)
	}
	if !strings.Contains(got, "--password ***") {
		t.Fatalf("redacted command = %q, want --password ***", got)
	}

	got = redactNATSArgs([]string{"-s", "nats://localhost:4222", "request", "--replies", "1", "--", "svc.echo", "secret-body"})
	if strings.Contains(got, "secret-body") {
		t.Fatalf("request body leaked in %q", got)
	}
	if !strings.Contains(got, "-- svc.echo ***") {
		t.Fatalf("redacted request = %q, want body ***", got)
	}

	got = redactNATSArgs([]string{"-s", "nats://localhost:4222", "reply", "--count", "1", "--", "svc.echo", "secret-reply"})
	if strings.Contains(got, "secret-reply") {
		t.Fatalf("reply body leaked in %q", got)
	}
	if !strings.Contains(got, "-- svc.echo ***") {
		t.Fatalf("redacted reply = %q, want body ***", got)
	}
}

func TestSuccessfulReplyCompletion(t *testing.T) {
	t.Parallel()

	args := []string{"-s", "nats://localhost:4222", "reply", "--count", "1", "--", "svc.echo", "ok"}
	if !successfulReplyCompletion(args, "[#0] Received on subject \"svc.echo\":\nhello") {
		t.Fatal("expected completed reply to be treated as success")
	}
	if successfulReplyCompletion(args, "Listening on \"svc.echo\" in group \"NATS-RPLY-22\"") {
		t.Fatal("listen-only reply output should not count as completed")
	}
	if successfulReplyCompletion([]string{"-s", "nats://localhost:4222", "request", "--", "svc.echo", "hi"}, "Received on subject") {
		t.Fatal("non-reply command should not use reply completion")
	}
}
