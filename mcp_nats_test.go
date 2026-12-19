package mcpnats

import "testing"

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
