package tools

import (
	"context"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

const (
	defaultRequestCount        = 1
	maxRequestCount            = 10
	defaultRequestReplies      = 1
	maxRequestReplies          = 10
	defaultRequestReplyTimeout = "300ms"
)

// RequestTools represents NATS request-reply tools.
type RequestTools struct {
	nats *NATSServerTools
}

// NewRequestTools creates a new RequestTools instance.
func NewRequestTools(nats *NATSServerTools) *RequestTools {
	return &RequestTools{nats: nats}
}

func (r *RequestTools) isAccountNameRequired() bool {
	return common.IsAccountNameRequired()
}

// GetTools implements the ToolCategory interface.
func (r *RequestTools) GetTools() []Tool {
	needsAccountName := r.isAccountNameRequired()

	return []Tool{
		{
			Tool: mcp.Tool{
				Name:        "request",
				Description: "Send a NATS request and wait for a reply",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: func() map[string]interface{} {
						props := map[string]interface{}{
							"subject": map[string]interface{}{
								"type":        "string",
								"description": "Subject to send the request to",
							},
							"body": map[string]interface{}{
								"type":        "string",
								"description": "Request body. Supports Go templates with {{.Count}}, {{.TimeStamp}}, {{.Unix}}, {{.UnixNano}}, {{.Time}}, {{.ID}}, and {{ Random min max }}",
							},
							"header": map[string]interface{}{
								"type":        "array",
								"items":       map[string]interface{}{"type": "string"},
								"description": "Adds headers to the message",
							},
							"count": map[string]interface{}{
								"type":        "integer",
								"description": "Send multiple requests",
								"default":     defaultRequestCount,
							},
							"replies": map[string]interface{}{
								"type":        "integer",
								"description": "Wait for multiple replies from services. 0 waits until reply_timeout",
								"default":     defaultRequestReplies,
							},
							"reply_timeout": map[string]interface{}{
								"type":        "string",
								"description": "Maximum timeout between incoming replies",
								"default":     defaultRequestReplyTimeout,
								"examples":    []string{"300ms", "1s", "5s"},
							},
							"raw": map[string]interface{}{
								"type":        "boolean",
								"description": "Show just the output received",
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
			Handler: r.requestHandler(),
		},
	}
}

func (r *RequestTools) requestHandler() server.ToolHandlerFunc {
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

		executor, err := r.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, fmt.Errorf("failed to get NATS executor: %w", err)
		}

		body, ok := stringFromArgs(argsMap, "body")
		if argsMap["body"] != nil && !ok {
			return nil, fmt.Errorf("body must be a string")
		}
		count, err := intFromArgs(argsMap, "count", defaultRequestCount)
		if err != nil {
			return nil, err
		}
		count, err = clampCount(count, defaultRequestCount, maxRequestCount)
		if err != nil {
			return nil, err
		}

		replies, err := intFromArgs(argsMap, "replies", defaultRequestReplies)
		if err != nil {
			return nil, err
		}
		if replies < 0 {
			return nil, fmt.Errorf("replies must be zero or positive")
		}
		if replies > maxRequestReplies {
			return nil, fmt.Errorf("replies %d exceeds maximum %d", replies, maxRequestReplies)
		}

		replyTimeout, err := durationFromArgs(argsMap, "reply_timeout", defaultRequestReplyTimeout, maxWatchTimeout)
		if err != nil {
			return nil, err
		}
		wait, err := requestWaitTimeout(replyTimeout, replies)
		if err != nil {
			return nil, err
		}

		headers, err := stringSliceFromArgs(argsMap, "header")
		if err != nil {
			return nil, err
		}
		raw, err := boolFromArgs(argsMap, "raw")
		if err != nil {
			return nil, err
		}

		tmpl, err := template.New("message").Funcs(template.FuncMap{
			"Random": generateRandomString,
		}).Parse(body)
		if err != nil {
			return nil, fmt.Errorf("failed to parse message template: %w", err)
		}

		var results []string
		for i := 0; i < count; i++ {
			now := time.Now()
			data := templateData{
				Count:     i + 1,
				TimeStamp: now.Format(time.RFC3339),
				Unix:      now.Unix(),
				UnixNano:  now.UnixNano(),
				Time:      now,
				ID:        uuid.New().String(),
			}

			var msgBuilder strings.Builder
			if err := tmpl.Execute(&msgBuilder, data); err != nil {
				return nil, fmt.Errorf("failed to execute message template: %w", err)
			}

			cliArgs := []string{"request", "--replies", fmt.Sprintf("%d", replies), "--reply-timeout", replyTimeout.String()}
			for _, header := range headers {
				cliArgs = append(cliArgs, "--header", header)
			}
			if raw {
				cliArgs = append(cliArgs, "--raw")
			}
			// nats request has no stdin flag; the body is a positional argument.
			// "--" keeps subject/body from being parsed as CLI flags such as --translate.
			cliArgs = append(cliArgs, "--", subject, msgBuilder.String())

			output, err := executor.ExecuteTimeout(ctx, wait, cliArgs...)
			if err != nil {
				return nil, fmt.Errorf("failed to send request: %w", err)
			}
			results = append(results, output)
		}

		return mcp.NewToolResultText(strings.Join(results, "\n")), nil
	}
}

func requestWaitTimeout(replyTimeout time.Duration, replies int) (time.Duration, error) {
	n := replies
	if n <= 0 {
		n = 1
	}
	cliWait := replyTimeout * time.Duration(n)
	if cliWait > common.MaxWatchTimeout {
		return 0, fmt.Errorf("request wait %s exceeds maximum %s", cliWait, common.MaxWatchTimeout)
	}
	wait := cliWait + time.Second
	if wait > common.MaxWatchTimeout {
		wait = common.MaxWatchTimeout
	}
	if wait < time.Second {
		wait = time.Second
	}
	return wait, nil
}
