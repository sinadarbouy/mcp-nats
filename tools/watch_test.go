package tools

import (
	"testing"
	"time"

	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func TestWatchTimeoutFromArgs(t *testing.T) {
	t.Parallel()

	got, err := watchTimeoutFromArgs(map[string]interface{}{})
	if err != nil {
		t.Fatalf("missing timeout: %v", err)
	}
	if got != common.DefaultWatchTimeout {
		t.Fatalf("missing timeout = %s, want %s", got, common.DefaultWatchTimeout)
	}

	got, err = watchTimeoutFromArgs(map[string]interface{}{"timeout": "15s"})
	if err != nil {
		t.Fatalf("string timeout: %v", err)
	}
	if got != 15*time.Second {
		t.Fatalf("string timeout = %s, want 15s", got)
	}

	if _, err := watchTimeoutFromArgs(map[string]interface{}{"timeout": 5.0}); err == nil {
		t.Fatal("expected non-string timeout error")
	}
}
