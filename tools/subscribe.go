package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

const (
	defaultSubscribeCount = 10
	maxSubscribeCount     = 100
)

// SubscribeTools represents bounded core NATS subscription tools.
type SubscribeTools struct {
	nats *NATSServerTools
}

// NewSubscribeTools creates a new SubscribeTools instance.
func NewSubscribeTools(nats *NATSServerTools) *SubscribeTools {
	return &SubscribeTools{nats: nats}
}

func (s *SubscribeTools) isAccountNameRequired() bool {
	return common.IsAccountNameRequired()
}

// GetTools implements the ToolCategory interface.
func (s *SubscribeTools) GetTools() []Tool {
	needsAccountName := s.isAccountNameRequired()

	return []Tool{
		{
			Tool: mcp.Tool{
				Name:        "subscribe",
				Description: "Collect core NATS messages for a bounded window and return",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: func() map[string]interface{} {
						props := map[string]interface{}{
							"subject": map[string]interface{}{
								"type":        "string",
								"description": "Subject or wildcard to subscribe to",
							},
							"queue": map[string]interface{}{
								"type":        "string",
								"description": "Optional queue group name",
							},
							"count": map[string]interface{}{
								"type":        "integer",
								"description": "Return after receiving this many messages",
								"default":     defaultSubscribeCount,
							},
							"timeout": map[string]interface{}{
								"type":        "string",
								"description": "How long to collect messages before returning (for example 5s). Defaults to 5s, maximum 60s",
								"examples":    []string{"5s", "15s", "60s"},
							},
							"raw": map[string]interface{}{
								"type":        "boolean",
								"description": "Show the raw data received",
								"default":     false,
							},
						}
						if needsAccountName {
							props["account_name"] = map[string]interface{}{
								"type":        "string",
								"description": "The NATS account to use (required for credentials-based authentication)",
							}
						}
						return props
					}(),
					Required: func() []string {
						if needsAccountName {
							return []string{"account_name", "subject"}
						}
						return []string{"subject"}
					}(),
				},
			},
			Handler: s.subscribeHandler(),
		},
	}
}

func (s *SubscribeTools) subscribeHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := common.DetermineAccountName(argsMap)
		if err != nil {
			return nil, err
		}

		subject, err := requiredStringFromArgs(argsMap, "subject")
		if err != nil {
			return nil, err
		}

		count, err := intFromArgs(argsMap, "count", defaultSubscribeCount)
		if err != nil {
			return nil, err
		}
		count, err = clampCount(count, defaultSubscribeCount, maxSubscribeCount)
		if err != nil {
			return nil, err
		}

		timeout, err := watchTimeoutFromArgs(argsMap)
		if err != nil {
			return nil, err
		}

		executor, err := s.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, fmt.Errorf("failed to get NATS executor: %w", err)
		}

		raw, err := boolFromArgs(argsMap, "raw")
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"subscribe", "--count", fmt.Sprintf("%d", count)}
		if queue, ok := stringFromArgs(argsMap, "queue"); ok && queue != "" {
			cliArgs = append(cliArgs, "--queue", queue)
		}
		if raw {
			cliArgs = append(cliArgs, "--raw")
		}
		cliArgs = append(cliArgs, "--", subject)

		output, err := executor.ExecuteWatch(ctx, timeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}
