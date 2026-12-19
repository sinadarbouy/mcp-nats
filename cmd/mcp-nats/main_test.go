package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/internal/logger"
)

func TestMain(m *testing.M) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	os.Exit(m.Run())
}

func TestHandleLivez(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/livez", nil)
	rec := httptest.NewRecorder()

	handleLivez(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("expected body ok, got %q", rec.Body.String())
	}
}

func TestHandleReadyzUnavailable(t *testing.T) {
	t.Setenv("NATS_URL", "nats://127.0.0.1:1")

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	handleReadyz(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d", http.StatusServiceUnavailable, rec.Code)
	}
}

func TestCheckNATSConnectivityReachable(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer func() { _ = listener.Close() }()

	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			_ = conn.Close()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := checkNATSConnectivity(ctx, listener.Addr().String()); err != nil {
		t.Fatalf("expected reachable listener to pass readiness check: %v", err)
	}
}

func TestHTTPMuxServesMetrics(t *testing.T) {
	mux := newHTTPMux("/mcp", http.NotFoundHandler())
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Fatalf("metrics body missing go_goroutines: %s", rec.Body.String())
	}
}

func TestSSEMuxServesMetrics(t *testing.T) {
	mux := newSSEHTTPMux(server.NewSSEServer(server.NewMCPServer("test", "0.0.0")))
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Fatalf("metrics body missing go_goroutines: %s", rec.Body.String())
	}
}

func TestValidateNATSAuthFiles(t *testing.T) {
	dir := t.TempDir()
	nkey := filepath.Join(dir, "user.nk")
	cert := filepath.Join(dir, "cert.pem")
	key := filepath.Join(dir, "key.pem")
	if err := os.WriteFile(nkey, []byte("seed"), 0o600); err != nil {
		t.Fatalf("write nkey: %v", err)
	}
	if err := os.WriteFile(cert, []byte("cert"), 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(key, []byte("key"), 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}

	t.Setenv("NATS_NKEY", "")
	t.Setenv("NATS_CERT", "")
	t.Setenv("NATS_KEY", "")
	t.Setenv("NATS_CA", "")
	if err := validateNATSAuthFiles(); err != nil {
		t.Fatalf("empty auth files: %v", err)
	}

	t.Setenv("NATS_NKEY", nkey)
	t.Setenv("NATS_CERT", cert)
	t.Setenv("NATS_KEY", key)
	if err := validateNATSAuthFiles(); err != nil {
		t.Fatalf("valid auth files: %v", err)
	}

	t.Setenv("NATS_NKEY", filepath.Join(dir, "missing.nk"))
	if err := validateNATSAuthFiles(); err == nil {
		t.Fatal("expected missing nkey file error")
	}

	t.Setenv("NATS_NKEY", nkey)
	t.Setenv("NATS_KEY", "")
	if err := validateNATSAuthFiles(); err == nil {
		t.Fatal("expected unpaired TLS cert/key error")
	}
}

func TestNewServerOmitsUnusedResourceAndPromptCapabilities(t *testing.T) {
	s, err := newServer(false)
	if err != nil {
		t.Fatalf("newServer: %v", err)
	}

	c, err := client.NewInProcessClient(s)
	if err != nil {
		t.Fatalf("NewInProcessClient: %v", err)
	}
	defer func() { _ = c.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.Start(ctx); err != nil {
		t.Fatalf("client Start: %v", err)
	}

	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{Name: "capability-test", Version: "1.0.0"}
	result, err := c.Initialize(ctx, initReq)
	if err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	if result.Capabilities.Resources != nil {
		t.Fatalf("expected no resource capabilities, got %+v", result.Capabilities.Resources)
	}
	if result.Capabilities.Prompts != nil {
		t.Fatalf("expected no prompt capabilities, got %+v", result.Capabilities.Prompts)
	}
	if result.Capabilities.Tools == nil {
		t.Fatal("expected tools capability to remain enabled")
	}
}
