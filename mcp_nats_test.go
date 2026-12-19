package mcpnats

import (
	"context"
	"strings"
	"testing"
)

func TestValidateNatsURLAllowsTLS(t *testing.T) {
	t.Parallel()

	if err := validateNatsURL("tls://127.0.0.1:4222"); err != nil {
		t.Fatalf("tls URL: %v", err)
	}
	if err := validateNatsURL("nats://127.0.0.1:4222"); err != nil {
		t.Fatalf("nats URL: %v", err)
	}
	if err := validateNatsURL("http://127.0.0.1:4222"); err == nil {
		t.Fatal("expected invalid scheme error")
	}
}

func TestWithAuthContextUsesNKey(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "")
	t.Setenv("NATS_USER", "")
	t.Setenv("NATS_PASSWORD", "")
	t.Setenv("NATS_NKEY", "/keys/user.nk")
	t.Setenv("NATS_CERT", "")
	t.Setenv("NATS_KEY", "")
	t.Setenv("NATS_CA", "")
	t.Setenv("NATS_TLS_FIRST", "")

	ctx := withAuthContext(context.Background(), "tls://127.0.0.1:4222", "creds")
	strategy, err := GetAuthStrategyFromContext(ctx)
	if err != nil {
		t.Fatalf("strategy: %v", err)
	}
	args := strings.Join(strategy.BuildArgs("tls://127.0.0.1:4222"), " ")
	if !strings.Contains(args, "--nkey /keys/user.nk") {
		t.Fatalf("args %q missing nkey", args)
	}
}
