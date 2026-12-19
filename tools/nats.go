package tools

import (
	"context"
	"fmt"

	mcpnats "github.com/sinadarbouy/mcp-nats"
	"github.com/sinadarbouy/mcp-nats/internal/logger"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

// NATSServerTools contains all NATS server-related tool definitions
type NATSServerTools struct {
	executors      map[string]*common.NATSExecutor
	serverTools    *ServerTools
	streamTools    *StreamTools
	kvTools        *KVTools
	publishTools   *PublishTools
	requestTools   *RequestTools
	subscribeTools *SubscribeTools
	consumerTools  *ConsumerTools
	microTools     *MicroTools
	replyTools     *ReplyTools
	accountTools   *AccountTools
	rttTools       *RTTTools
	objectTools    *ObjectTools
}

// NewNATSServerTools creates a new instance of NATSServerTools
func NewNATSServerTools() (*NATSServerTools, error) {
	n := &NATSServerTools{
		executors: make(map[string]*common.NATSExecutor),
	}

	// Initialize tool categories
	n.serverTools = NewServerTools(n)
	n.streamTools = NewStreamTools(n)
	n.kvTools = NewKVTools(n)
	n.publishTools = NewPublishTools(n)
	n.requestTools = NewRequestTools(n)
	n.subscribeTools = NewSubscribeTools(n)
	n.consumerTools = NewConsumerTools(n)
	n.microTools = NewMicroTools(n)
	n.replyTools = NewReplyTools(n)
	n.accountTools = NewAccountTools(n)
	n.rttTools = NewRTTTools(n)
	n.objectTools = NewObjectTools(n)
	logger.Info("Initialized NATS server tools")

	return n, nil
}

// GetExecutor returns the executor for the specified account
func (n *NATSServerTools) GetExecutor(ctx context.Context, accountName string) (*common.NATSExecutor, error) {
	// Try to get existing executor
	if executor, ok := n.executors[accountName]; ok {
		return executor, nil
	}

	natsURL, err := mcpnats.GetNatsURLFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get NATS URL: %w", err)
	}

	// Try to get authentication strategy first (for anonymous/user-pass auth)
	authStrategy, err := mcpnats.GetAuthStrategyFromContext(ctx)
	if err == nil {
		// Use authentication strategy
		executor := &common.NATSExecutor{
			URL:      natsURL,
			Strategy: authStrategy,
		}

		// Cache the executor
		n.executors[accountName] = executor
		return executor, nil
	}

	// Fall back to credentials-based authentication
	creds, err := mcpnats.GetCredsFromContext(ctx, accountName)
	if err != nil {
		return nil, fmt.Errorf("failed to get credentials for account %s: %v", accountName, err)
	}

	// Create new executor
	executor, err := common.NewNATSExecutor(natsURL, creds)
	if err != nil {
		return nil, fmt.Errorf("failed to create executor for account %s: %v", accountName, err)
	}

	// Cache the executor
	n.executors[accountName] = executor
	return executor, nil
}

// Cleanup removes all temporary credential files
func (n *NATSServerTools) Cleanup() {
	for _, executor := range n.executors {
		if err := executor.Cleanup(); err != nil {
			logger.Error("Failed to cleanup executor",
				"error", err,
				"account", executor.GetAccountName(),
			)
		}
	}
}

// ServerTools returns the server tools category
func (n *NATSServerTools) ServerTools() ToolCategory {
	return n.serverTools
}

// StreamTools returns the stream tools category
func (n *NATSServerTools) StreamTools() ToolCategory {
	return n.streamTools
}

// KVTools returns the KV tools category
func (n *NATSServerTools) KVTools() ToolCategory {
	return n.kvTools
}

// PublishTools returns the publish tools category
func (n *NATSServerTools) PublishTools() ToolCategory {
	return n.publishTools
}

// RequestTools returns the request tools category
func (n *NATSServerTools) RequestTools() ToolCategory {
	return n.requestTools
}

// SubscribeTools returns the subscribe tools category
func (n *NATSServerTools) SubscribeTools() ToolCategory {
	return n.subscribeTools
}

// ConsumerTools returns the consumer tools category
func (n *NATSServerTools) ConsumerTools() ToolCategory {
	return n.consumerTools
}

// MicroTools returns the micro tools category
func (n *NATSServerTools) MicroTools() ToolCategory {
	return n.microTools
}

// ReplyTools returns the reply tools category
func (n *NATSServerTools) ReplyTools() ToolCategory {
	return n.replyTools
}

// AccountTools returns the account tools category
func (n *NATSServerTools) AccountTools() ToolCategory {
	return n.accountTools
}

// RTTTools returns the RTT tools category
func (n *NATSServerTools) RTTTools() ToolCategory {
	return n.rttTools
}

// ObjectTools returns the object tools category
func (n *NATSServerTools) ObjectTools() ToolCategory {
	return n.objectTools
}

// toolCategories returns all tool categories in registration order.
func (n *NATSServerTools) toolCategories() []ToolCategory {
	return []ToolCategory{
		n.ServerTools(),
		n.StreamTools(),
		n.ConsumerTools(),
		n.KVTools(),
		n.PublishTools(),
		n.RequestTools(),
		n.SubscribeTools(),
		n.MicroTools(),
		n.ReplyTools(),
		n.AccountTools(),
		n.RTTTools(),
		n.ObjectTools(),
	}
}

// ToolCount returns how many tools would be registered for the given readOnly flag.
func ToolCount(n *NATSServerTools, readOnly bool) int {
	count := 0
	for _, category := range n.toolCategories() {
		for _, tool := range category.GetTools() {
			if readOnly && IsMutatingTool(tool.Tool.Name) {
				continue
			}
			count++
		}
	}
	return count
}
