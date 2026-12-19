package common

import (
	"strings"
	"testing"
)

func TestAuthStrategyPrecedence(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "")
	t.Setenv("NATS_USER", "")
	t.Setenv("NATS_PASSWORD", "")
	t.Setenv("NATS_NKEY", "")

	if got := GetAuthStrategy(); got != "credentials" {
		t.Fatalf("default strategy = %q, want credentials", got)
	}

	t.Setenv("NATS_NKEY", "/tmp/user.nk")
	if got := GetAuthStrategy(); got != "nkey" {
		t.Fatalf("nkey strategy = %q, want nkey", got)
	}

	t.Setenv("NATS_USER", "mcp")
	t.Setenv("NATS_PASSWORD", "secret")
	if got := GetAuthStrategy(); got != "userpass" {
		t.Fatalf("userpass strategy = %q, want userpass", got)
	}

	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	if got := GetAuthStrategy(); got != "anonymous" {
		t.Fatalf("anonymous strategy = %q, want anonymous", got)
	}
}

func TestBuildArgsIncludesNKeyAndTLS(t *testing.T) {
	t.Setenv("NATS_CERT", "/tls/cert.pem")
	t.Setenv("NATS_KEY", "/tls/key.pem")
	t.Setenv("NATS_CA", "/tls/ca.pem")
	t.Setenv("NATS_TLS_FIRST", "true")

	nkeyArgs := strings.Join(NewNKeyAuthStrategy("/keys/user.nk").BuildArgs("nats://localhost:4222"), " ")
	for _, want := range []string{"--nkey /keys/user.nk", "--tlscert /tls/cert.pem", "--tlskey /tls/key.pem", "--tlsca /tls/ca.pem", "--tlsfirst"} {
		if !strings.Contains(nkeyArgs, want) {
			t.Fatalf("nkey args %q missing %q", nkeyArgs, want)
		}
	}

	userArgs := strings.Join(NewUserPassAuthStrategy("mcp", "secret").BuildArgs("nats://localhost:4222"), " ")
	if !strings.Contains(userArgs, "--tlsca /tls/ca.pem") {
		t.Fatalf("userpass args %q missing TLS CA", userArgs)
	}

	anonArgs := strings.Join(NewAnonymousAuthStrategy().BuildArgs("nats://localhost:4222"), " ")
	if !strings.Contains(anonArgs, "--tlscert /tls/cert.pem") {
		t.Fatalf("anonymous args %q missing TLS cert", anonArgs)
	}
}
