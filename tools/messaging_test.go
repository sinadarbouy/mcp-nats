package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	mcpnats "github.com/sinadarbouy/mcp-nats"
	"github.com/sinadarbouy/mcp-nats/internal/logger"
	"github.com/sinadarbouy/mcp-nats/test/utils/containers"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func TestRequestHandler_missingSubject(t *testing.T) {
	tools := NewRequestTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.requestHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{}},
	})
	if err == nil {
		t.Fatal("expected missing subject error")
	}
}

func TestRequestHandler_invalidReplyTimeout(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewRequestTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.requestHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject":       "svc.echo",
			"reply_timeout": 1.0,
		}},
	})
	if err == nil {
		t.Fatal("expected non-string reply_timeout error")
	}
}

func TestSubscribeHandler_invalidTimeout(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewSubscribeTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.subscribeHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "events.>",
			"timeout": 5.0,
		}},
	})
	if err == nil {
		t.Fatal("expected non-string timeout error")
	}
}

func TestSubscribeHandler_timeoutOverMax(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewSubscribeTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.subscribeHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "events.>",
			"timeout": "2m",
		}},
	})
	if err == nil {
		t.Fatal("expected max timeout error")
	}
}

func TestRequestHandler_nonStringBody(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewRequestTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.requestHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "svc.echo",
			"body":    12.0,
		}},
	})
	if err == nil {
		t.Fatal("expected non-string body error")
	}
}

func TestRequestWaitTimeout_rejectsCLIWaitOverMax(t *testing.T) {
	if _, err := requestWaitTimeout(7*time.Second, 10); err == nil {
		t.Fatal("expected request wait over max error")
	}
	got, err := requestWaitTimeout(300*time.Millisecond, 1)
	if err != nil {
		t.Fatalf("default wait: %v", err)
	}
	if got != 1300*time.Millisecond {
		t.Fatalf("default wait = %s, want 1.3s", got)
	}
}

func TestGenerateRandomString_invalidBounds(t *testing.T) {
	if _, err := generateRandomString(5, 1); err == nil {
		t.Fatal("expected invalid Random bounds error")
	}
}

func TestReadOnlyOmitsRequestKeepsSubscribe(t *testing.T) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	n, err := NewNATSServerTools()
	if err != nil {
		t.Fatalf("NewNATSServerTools: %v", err)
	}

	foundRequest := false
	foundSubscribe := false
	for _, cat := range n.toolCategories() {
		for _, tool := range cat.GetTools() {
			if tool.Tool.Name == "request" {
				foundRequest = true
				if !IsMutatingTool("request") {
					t.Fatal("request should be mutating")
				}
			}
			if tool.Tool.Name == "subscribe" {
				foundSubscribe = true
				if IsMutatingTool("subscribe") {
					t.Fatal("subscribe should be read-only")
				}
			}
		}
	}
	if !foundRequest || !foundSubscribe {
		t.Fatalf("catalog missing tools: request=%v subscribe=%v", foundRequest, foundSubscribe)
	}
}

func TestRequestAndSubscribeIntegration(t *testing.T) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	t.Setenv("NATS_NO_AUTHENTICATION", "true")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	natsC := containers.NewNatsContainer(ctx, t)
	t.Cleanup(func() {
		_ = natsC.Container.Terminate(context.Background())
	})
	natsURL := fmt.Sprintf("nats://%s:%s", natsC.Host, natsC.Port)
	t.Setenv("NATS_URL", natsURL)

	callCtx := mcpnats.WithNatsAuthConfig(
		mcpnats.WithNatsURL(context.Background(), natsURL),
		common.NewAnonymousAuthStrategy(),
	)

	natsTools, err := NewNATSServerTools()
	if err != nil {
		t.Fatalf("NewNATSServerTools: %v", err)
	}

	reply := exec.CommandContext(ctx, "nats", "-s", natsURL, "reply", "svc.echo", "pong")
	reply.Env = append(os.Environ(), "NATS_URL="+natsURL)
	if err := reply.Start(); err != nil {
		t.Fatalf("start reply: %v", err)
	}
	t.Cleanup(func() {
		_ = reply.Process.Kill()
		_ = reply.Wait()
	})
	time.Sleep(300 * time.Millisecond)

	reqResult, err := natsTools.RequestTools().(*RequestTools).requestHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject":       "svc.echo",
			"body":          "ping",
			"raw":           true,
			"reply_timeout": "2s",
		}},
	})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if !strings.Contains(toolText(t, reqResult), "pong") {
		t.Fatalf("request output = %q, want pong", toolText(t, reqResult))
	}

	subDone := make(chan *mcp.CallToolResult, 1)
	subErr := make(chan error, 1)
	go func() {
		result, err := natsTools.SubscribeTools().(*SubscribeTools).subscribeHandler()(callCtx, mcp.CallToolRequest{
			Params: mcp.CallToolParams{Arguments: map[string]any{
				"subject": "events.demo",
				"timeout": "3s",
				"count":   1.0,
				"raw":     true,
			}},
		})
		if err != nil {
			subErr <- err
			return
		}
		subDone <- result
	}()

	time.Sleep(300 * time.Millisecond)
	if _, err := natsTools.PublishTools().(*PublishTools).publishHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "events.demo",
			"body":    "hello-sub",
		}},
	}); err != nil {
		t.Fatalf("publish: %v", err)
	}

	select {
	case err := <-subErr:
		t.Fatalf("subscribe: %v", err)
	case result := <-subDone:
		if !strings.Contains(toolText(t, result), "hello-sub") {
			t.Fatalf("subscribe output = %q, want hello-sub", toolText(t, result))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("subscribe hung")
	}

	noReply, err := natsTools.RequestTools().(*RequestTools).requestHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject":       "svc.missing",
			"body":          "ping",
			"reply_timeout": "300ms",
		}},
	})
	if err != nil {
		t.Fatalf("request to missing responder: %v", err)
	}
	if !strings.Contains(strings.ToLower(toolText(t, noReply)), "no responder") {
		t.Fatalf("expected no-responder output, got %q", toolText(t, noReply))
	}

	injected, err := natsTools.RequestTools().(*RequestTools).requestHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject":       "svc.echo",
			"body":          "--translate=id",
			"raw":           true,
			"reply_timeout": "2s",
		}},
	})
	if err != nil {
		t.Fatalf("request with flag-like body: %v", err)
	}
	if strings.Contains(toolText(t, injected), "uid=") {
		t.Fatalf("request body was parsed as --translate: %q", toolText(t, injected))
	}
}

func toolText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if result == nil || len(result.Content) == 0 {
		t.Fatal("empty tool result")
	}
	text, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("unexpected content type %T", result.Content[0])
	}
	return text.Text
}
