package tools

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	mcpnats "github.com/sinadarbouy/mcp-nats"
	"github.com/sinadarbouy/mcp-nats/internal/logger"
	"github.com/sinadarbouy/mcp-nats/test/utils/containers"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func TestStreamRmRequiresConfirm(t *testing.T) {
	tools := NewStreamTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.streamRmHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "ORDERS",
		}},
	})
	if err == nil {
		t.Fatal("expected confirm error")
	}
}

func TestConsumerRmRequiresConfirm(t *testing.T) {
	tools := NewConsumerTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.consumerRmHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "ORDERS",
			"consumer":     "worker",
		}},
	})
	if err == nil {
		t.Fatal("expected confirm error")
	}
}

func TestStreamAddRejectsFlagLikeName(t *testing.T) {
	tools := NewStreamTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.streamAddHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "--config=/tmp/injected.json",
			"subjects":     []any{"orders.>"},
		}},
	})
	if err == nil {
		t.Fatal("expected flag-like stream name error")
	}
}

func TestConsumerAddRequiresTargetForPush(t *testing.T) {
	tools := NewConsumerTools(&NATSServerTools{executors: make(map[string]*common.NATSExecutor)})
	_, err := tools.consumerAddHandler()(context.Background(), mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "ORDERS",
			"consumer":     "pusher",
			"pull":         false,
		}},
	})
	if err == nil {
		t.Fatal("expected target error")
	}
}

func TestReadOnlyHidesStreamAndConsumerWrites(t *testing.T) {
	logger.Initialize(logger.Config{Level: logger.LevelError})
	n, err := NewNATSServerTools()
	if err != nil {
		t.Fatalf("NewNATSServerTools: %v", err)
	}

	writes := []string{"stream_add", "stream_rm", "consumer_add", "consumer_next"}
	reads := []string{"stream_info", "consumer_ls", "consumer_info"}
	seen := map[string]bool{}
	for _, cat := range n.toolCategories() {
		for _, tool := range cat.GetTools() {
			seen[tool.Tool.Name] = true
		}
	}
	for _, name := range writes {
		if !seen[name] {
			t.Fatalf("missing write tool %s", name)
		}
		if !IsMutatingTool(name) {
			t.Fatalf("%s should be mutating", name)
		}
	}
	for _, name := range reads {
		if !seen[name] {
			t.Fatalf("missing read tool %s", name)
		}
		if IsMutatingTool(name) {
			t.Fatalf("%s should be read-only", name)
		}
	}

	s := server.NewMCPServer("test", "0.0.1")
	RegisterTools(s, n, true)
	listed := s.ListTools()
	for _, name := range writes {
		if _, ok := listed[name]; ok {
			t.Fatalf("read-only server registered mutating tool %s", name)
		}
	}
	for _, name := range reads {
		if _, ok := listed[name]; !ok {
			t.Fatalf("read-only server missing %s", name)
		}
	}
}

func TestStreamAndConsumerIntegration(t *testing.T) {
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
	streamTools := natsTools.StreamTools().(*StreamTools)
	consumerTools := natsTools.ConsumerTools().(*ConsumerTools)
	publishTools := natsTools.PublishTools().(*PublishTools)

	mustCall := func(handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error), args map[string]any) string {
		t.Helper()
		result, err := handler(callCtx, mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: args}})
		if err != nil {
			t.Fatalf("tool call %v: %v", args, err)
		}
		return toolText(t, result)
	}

	mustCall(streamTools.streamAddHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"subjects":     []any{"orders.>"},
		"storage":      "memory",
	})
	mustCall(publishTools.publishHandler(), map[string]any{
		"subject": "orders.new",
		"body":    "order-1",
	})
	mustCall(consumerTools.consumerAddHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"consumer":     "worker",
	})

	info := mustCall(consumerTools.consumerInfoHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"consumer":     "worker",
	})
	if !strings.Contains(info, "worker") {
		t.Fatalf("consumer info = %q, want worker", info)
	}

	next := mustCall(consumerTools.consumerNextHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"consumer":     "worker",
		"raw":          true,
		"wait":         "3s",
	})
	if !strings.Contains(next, "order-1") {
		t.Fatalf("consumer_next = %q, want order-1", next)
	}

	start := time.Now()
	if _, err := consumerTools.consumerNextHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "ORDERS",
			"consumer":     "worker",
			"wait":         "2s",
		}},
	}); err == nil {
		t.Fatal("empty consumer_next should time out")
	}
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Fatalf("empty consumer_next waited %s, want about 2s", elapsed)
	}

	mustCall(consumerTools.consumerEditHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"consumer":     "worker",
		"description":  "phase2",
	})
	mustCall(consumerTools.consumerCopyHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"source":       "worker",
		"destination":  "worker-copy",
	})
	mustCall(streamTools.streamEditHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"description":  "phase2-stream",
	})

	if _, err := streamTools.streamPurgeHandler()(callCtx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{Arguments: map[string]any{
			"account_name": "SYS",
			"stream":       "ORDERS",
		}},
	}); err == nil {
		t.Fatal("purge without confirm should fail")
	}

	mustCall(streamTools.streamPurgeHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"confirm":      true,
	})
	mustCall(consumerTools.consumerRmHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"consumer":     "worker-copy",
		"confirm":      true,
	})
	mustCall(streamTools.streamSealHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"confirm":      true,
	})
	mustCall(streamTools.streamRmHandler(), map[string]any{
		"account_name": "SYS",
		"stream":       "ORDERS",
		"confirm":      true,
	})
}
