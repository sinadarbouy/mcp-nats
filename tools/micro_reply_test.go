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

func TestReplyHandler_requiresBodyOrEcho(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewReplyTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.replyHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"subject": "svc.echo"}},
	})
	if err == nil {
		t.Fatal("expected body or echo error")
	}
}

func TestReplyHandler_invalidTimeout(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewReplyTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.replyHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "svc.echo",
			"echo":    true,
			"timeout": 5.0,
		}},
	})
	if err == nil {
		t.Fatal("expected non-string timeout error")
	}
}

func TestReplyHandler_timeoutOverMax(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewReplyTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.replyHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "svc.echo",
			"echo":    true,
			"timeout": "2m",
		}},
	})
	if err == nil {
		t.Fatal("expected max timeout error")
	}
}

func TestReplyHandler_rejectsFlagLikeSubject(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewReplyTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.replyHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"subject": "--translate",
			"echo":    true,
		}},
	})
	if err == nil {
		t.Fatal("expected flag-like subject error")
	}
}

func TestMicroInfo_rejectsFlagLikeService(t *testing.T) {
	t.Setenv("NATS_NO_AUTHENTICATION", "true")
	tools := NewMicroTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.microServiceHandler("info", true)(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{"service": "--help"}},
	})
	if err == nil {
		t.Fatal("expected flag-like service error")
	}
}

func TestReplySchemaOmitsCommand(t *testing.T) {
	tools := NewReplyTools(&NATSServerTools{})
	for _, tool := range tools.GetTools() {
		if _, ok := tool.Tool.InputSchema.Properties["command"]; ok {
			t.Fatal("reply schema must not expose command")
		}
	}
}

func TestReadOnlyOmitsReplyKeepsMicro(t *testing.T) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	n, err := NewNATSServerTools()
	if err != nil {
		t.Fatalf("NewNATSServerTools: %v", err)
	}
	foundReply := false
	foundMicro := false
	for _, cat := range n.toolCategories() {
		for _, tool := range cat.GetTools() {
			if tool.Tool.Name == "reply" {
				foundReply = true
				if !IsMutatingTool("reply") {
					t.Fatal("reply should be mutating")
				}
			}
			if tool.Tool.Name == "micro_list" {
				foundMicro = true
				if IsMutatingTool("micro_list") {
					t.Fatal("micro_list should be read-only")
				}
			}
		}
	}
	if !foundReply || !foundMicro {
		t.Fatalf("catalog missing tools: reply=%v micro_list=%v", foundReply, foundMicro)
	}
}

func TestMicroAndReplyIntegration(t *testing.T) {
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

	serve := exec.CommandContext(ctx, "nats", "-s", natsURL, "micro", "serve", "demo")
	serve.Env = append(os.Environ(), "NATS_URL="+natsURL)
	if err := serve.Start(); err != nil {
		t.Fatalf("start micro serve: %v", err)
	}
	t.Cleanup(func() {
		_ = serve.Process.Kill()
		_ = serve.Wait()
	})
	time.Sleep(400 * time.Millisecond)

	list, err := natsTools.MicroTools().(*MicroTools).microListHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{}},
	})
	if err != nil {
		t.Fatalf("micro_list: %v", err)
	}
	if strings.TrimSpace(toolText(t, list)) == "" || toolText(t, list) == "[]" {
		t.Fatalf("micro_list output = %q, want a discovered service", toolText(t, list))
	}

	replyDone := make(chan *mcp.CallToolResult, 1)
	replyErr := make(chan error, 1)
	go func() {
		result, err := natsTools.ReplyTools().(*ReplyTools).replyHandler()(callCtx, mcp.CallToolRequest{
			Params: mcp.CallToolParams{Arguments: map[string]any{
				"subject": "svc.mcp",
				"echo":    true,
				"timeout": "4s",
				"count":   1.0,
			}},
		})
		if err != nil {
			replyErr <- err
			return
		}
		replyDone <- result
	}()
	time.Sleep(300 * time.Millisecond)

	reqOut, err := exec.CommandContext(ctx, "nats", "-s", natsURL, "request", "svc.mcp", "hello-reply", "--raw", "--reply-timeout", "2s").CombinedOutput()
	if err != nil {
		t.Fatalf("cli request: %v output=%s", err, reqOut)
	}
	if !strings.Contains(string(reqOut), "hello-reply") {
		t.Fatalf("cli request output = %q, want hello-reply", reqOut)
	}

	select {
	case err := <-replyErr:
		t.Fatalf("reply: %v", err)
	case result := <-replyDone:
		if !strings.Contains(toolText(t, result), "hello-reply") {
			t.Fatalf("reply output = %q, want hello-reply", toolText(t, result))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reply hung")
	}
}
