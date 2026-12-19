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
