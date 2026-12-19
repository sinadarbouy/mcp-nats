package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

const defaultReplyCount = 1
const maxReplyCount = 10

// ReplyTools represents a bounded NATS reply helper.
type ReplyTools struct {
	nats *NATSServerTools
}

// NewReplyTools creates a new ReplyTools instance.
func NewReplyTools(nats *NATSServerTools) *ReplyTools {
	return &ReplyTools{nats: nats}
}

func (r *ReplyTools) isAccountNameRequired() bool {
	return common.IsAccountNameRequired()
}

// GetTools implements the ToolCategory interface.
func (r *ReplyTools) GetTools() []Tool {
	needsAccountName := r.isAccountNameRequired()

	return []Tool{
		{
			Tool: mcp.Tool{
				Name:        "reply",
				Description: "Reply to NATS requests for a bounded window",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: func() map[string]interface{} {
						props := map[string]interface{}{
							"subject": map[string]interface{}{
								"type":        "string",
								"description": "Subject to listen on",
							},
							"body": map[string]interface{}{
								"type":        "string",
								"description": "Reply body",
							},
							"echo": map[string]interface{}{
								"type":        "boolean",
								"description": "Echo back the request payload",
								"default":     false,
							},
							"queue": map[string]interface{}{
								"type":        "string",
								"description": "Optional queue group name",
							},
							"header": map[string]interface{}{
								"type":        "array",
								"items":       map[string]interface{}{"type": "string"},
								"description": "Adds headers to the reply",
							},
							"count": map[string]interface{}{
								"type":        "integer",
								"description": "Stop after this many replies",
								"default":     defaultReplyCount,
							},
							"timeout": map[string]interface{}{
								"type":        "string",
								"description": "How long to wait for requests before returning (for example 5s). Defaults to 5s, maximum 60s",
								"examples":    []string{"5s", "15s", "60s"},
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
			Handler: r.replyHandler(),
		},
	}
}

func (r *ReplyTools) replyHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := common.DetermineAccountName(argsMap)
		if err != nil {
			return nil, err
		}
		subject, err := requiredCLIName(argsMap, "subject")
		if err != nil {
			return nil, err
		}

		echo, err := boolFromArgs(argsMap, "echo")
		if err != nil {
			return nil, err
		}
		body, ok := stringFromArgs(argsMap, "body")
		if argsMap["body"] != nil && !ok {
			return nil, fmt.Errorf("body must be a string")
		}
		if echo && body != "" {
			return nil, fmt.Errorf("body cannot be set when echo is true")
		}
		if !echo && body == "" {
			return nil, fmt.Errorf("body or echo is required")
		}

		count, err := intFromArgs(argsMap, "count", defaultReplyCount)
		if err != nil {
			return nil, err
		}
		count, err = clampCount(count, defaultReplyCount, maxReplyCount)
		if err != nil {
			return nil, err
		}
		timeout, err := watchTimeoutFromArgs(argsMap)
		if err != nil {
			return nil, err
		}

		executor, err := r.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"reply", "--count", fmt.Sprintf("%d", count)}
		if echo {
			cliArgs = append(cliArgs, "--echo")
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "queue", "--queue")
		if err != nil {
			return nil, err
		}
		if queue, ok := stringFromArgs(argsMap, "queue"); ok && queue != "" {
			if err := rejectFlagLike("queue", queue); err != nil {
				return nil, err
			}
		}
		headers, err := stringSliceFromArgs(argsMap, "header")
		if err != nil {
			return nil, err
		}
		if err := rejectFlagLikeValues("header", headers); err != nil {
			return nil, err
		}
		for _, header := range headers {
			cliArgs = append(cliArgs, "--header", header)
		}
		cliArgs = append(cliArgs, "--", subject)
		if !echo {
			cliArgs = append(cliArgs, body)
		}

		output, err := executor.ExecuteTimeout(ctx, timeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		if !replyAnswered(output) {
			return nil, fmt.Errorf("reply completed without receiving a request")
		}
		return mcp.NewToolResultText(output), nil
	}
}

func replyAnswered(output string) bool {
	return common.ReplyCompleted(output)
}
