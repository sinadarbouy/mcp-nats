package tools

import (
	"testing"
	"time"
)

func TestIntFromArgs(t *testing.T) {
	t.Parallel()

	got, err := intFromArgs(map[string]interface{}{}, "count", 3)
	if err != nil {
		t.Fatalf("missing count: %v", err)
	}
	if got != 3 {
		t.Fatalf("missing count = %d, want 3", got)
	}

	got, err = intFromArgs(map[string]interface{}{"count": 4.0}, "count", 1)
	if err != nil {
		t.Fatalf("float count: %v", err)
	}
	if got != 4 {
		t.Fatalf("float count = %d, want 4", got)
	}

	if _, err := intFromArgs(map[string]interface{}{"count": "4"}, "count", 1); err == nil {
		t.Fatal("expected integer type error")
	}
	if _, err := intFromArgs(map[string]interface{}{"count": 1.9}, "count", 1); err == nil {
		t.Fatal("expected non-integral count error")
	}
}

func TestBoolFromArgs(t *testing.T) {
	t.Parallel()

	got, err := boolFromArgs(map[string]interface{}{}, "raw")
	if err != nil {
		t.Fatalf("missing raw: %v", err)
	}
	if got {
		t.Fatal("missing raw = true, want false")
	}

	got, err = boolFromArgs(map[string]interface{}{"raw": true}, "raw")
	if err != nil {
		t.Fatalf("bool raw: %v", err)
	}
	if !got {
		t.Fatal("bool raw = false, want true")
	}

	if _, err := boolFromArgs(map[string]interface{}{"raw": "true"}, "raw"); err == nil {
		t.Fatal("expected boolean type error")
	}
}

func TestDurationFromArgs(t *testing.T) {
	t.Parallel()

	got, err := durationFromArgs(map[string]interface{}{}, "reply_timeout", "300ms", time.Minute)
	if err != nil {
		t.Fatalf("default duration: %v", err)
	}
	if got != 300*time.Millisecond {
		t.Fatalf("default duration = %s, want 300ms", got)
	}

	if _, err := durationFromArgs(map[string]interface{}{"reply_timeout": 1.0}, "reply_timeout", "300ms", time.Minute); err == nil {
		t.Fatal("expected non-string duration error")
	}
	if _, err := durationFromArgs(map[string]interface{}{"reply_timeout": "2m"}, "reply_timeout", "300ms", time.Minute); err == nil {
		t.Fatal("expected max duration error")
	}
}

func TestRequiredCLINameRejectsFlagLikeValues(t *testing.T) {
	t.Parallel()

	if _, err := requiredCLIName(map[string]interface{}{"stream": "--config=/tmp/injected.json"}, "stream"); err == nil {
		t.Fatal("expected flag-like stream name error")
	}
	got, err := requiredCLIName(map[string]interface{}{"stream": "ORDERS"}, "stream")
	if err != nil {
		t.Fatalf("valid stream: %v", err)
	}
	if got != "ORDERS" {
		t.Fatalf("stream = %q, want ORDERS", got)
	}
}

func TestSubjectsFromArgsRequiresArray(t *testing.T) {
	t.Parallel()

	got, err := subjectsFromArgs(map[string]interface{}{"subjects": []interface{}{"orders.>"}})
	if err != nil {
		t.Fatalf("array subjects: %v", err)
	}
	if len(got) != 1 || got[0] != "orders.>" {
		t.Fatalf("subjects = %v, want [orders.>]", got)
	}
	if _, err := subjectsFromArgs(map[string]interface{}{"subjects": "orders.>"}); err == nil {
		t.Fatal("expected string subjects error")
	}
	if _, err := subjectsFromArgs(map[string]interface{}{"subjects": []interface{}{"--output=/tmp/x"}}); err == nil {
		t.Fatal("expected flag-like subject error")
	}
}

func TestAppendOptionalStringFlag(t *testing.T) {
	t.Parallel()

	got, err := appendOptionalStringFlag(nil, map[string]interface{}{"storage": "memory"}, "storage", "--storage")
	if err != nil {
		t.Fatalf("string storage: %v", err)
	}
	if len(got) != 1 || got[0] != "--storage=memory" {
		t.Fatalf("storage flag = %v, want [--storage=memory]", got)
	}
	if _, err := appendOptionalStringFlag(nil, map[string]interface{}{"storage": 1}, "storage", "--storage"); err == nil {
		t.Fatal("expected non-string storage error")
	}
}

func TestAppendOptionalIntFlag(t *testing.T) {
	t.Parallel()

	got, err := appendOptionalIntFlag(nil, map[string]interface{}{"replicas": 3.0}, "replicas", "--replicas", 1)
	if err != nil {
		t.Fatalf("replicas: %v", err)
	}
	if len(got) != 2 || got[0] != "--replicas" || got[1] != "3" {
		t.Fatalf("replicas flag = %v, want [--replicas 3]", got)
	}
	if _, err := appendOptionalIntFlag(nil, map[string]interface{}{"replicas": 0.0}, "replicas", "--replicas", 1); err == nil {
		t.Fatal("expected replicas minimum error")
	}
	got, err = appendOptionalIntFlag(nil, map[string]interface{}{"max_msgs": 0.0}, "max_msgs", "--max-msgs", 0)
	if err != nil {
		t.Fatalf("max_msgs 0: %v", err)
	}
	if len(got) != 2 || got[1] != "0" {
		t.Fatalf("max_msgs flag = %v, want [--max-msgs 0]", got)
	}
}

func TestClampCount(t *testing.T) {
	t.Parallel()

	got, err := clampCount(0, 10, 100)
	if err != nil {
		t.Fatalf("zero count: %v", err)
	}
	if got != 10 {
		t.Fatalf("zero count = %d, want 10", got)
	}
	if _, err := clampCount(101, 10, 100); err == nil {
		t.Fatal("expected max count error")
	}
	if _, err := clampCount(-1, 10, 100); err == nil {
		t.Fatal("expected negative count error")
	}
}
