package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

const (
	defaultConsumerNextCount = 1
	maxConsumerNextCount     = 10
	defaultConsumerWait      = "5s"
)

// ConsumerTools represents JetStream consumer tools.
type ConsumerTools struct {
	nats *NATSServerTools
}

// NewConsumerTools creates a new ConsumerTools instance.
func NewConsumerTools(nats *NATSServerTools) *ConsumerTools {
	return &ConsumerTools{nats: nats}
}

// GetTools implements the ToolCategory interface.
func (c *ConsumerTools) GetTools() []Tool {
	return []Tool{
		c.readTool("consumer_ls", "List JetStream consumers", []string{"account_name", "stream"}, c.consumerLsHandler()),
		c.readTool("consumer_info", "Show JetStream consumer information", []string{"account_name", "stream", "consumer"}, c.consumerInfoHandler()),
		c.readTool("consumer_report", "Report JetStream consumer statistics", []string{"account_name", "stream"}, c.consumerReportHandler()),
		{
			Tool: mcp.Tool{
				Name:        "consumer_add",
				Description: "Create a JetStream consumer",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"consumer":     map[string]interface{}{"type": "string", "description": "Consumer name"},
						"pull":         map[string]interface{}{"type": "boolean", "description": "Create a pull consumer", "default": true},
						"filter":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Filter stream subjects"},
						"ack":          map[string]interface{}{"type": "string", "description": "Acknowledgement policy: none, all, or explicit"},
						"deliver":      map[string]interface{}{"type": "string", "description": "Start policy such as all, new, or last"},
						"description":  map[string]interface{}{"type": "string", "description": "Consumer description"},
						"target":       map[string]interface{}{"type": "string", "description": "Push delivery target subject; required when pull is false"},
					},
					Required: []string{"account_name", "stream", "consumer"},
				},
			},
			Handler: c.consumerAddHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "consumer_edit",
				Description: "Edit a JetStream consumer",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"consumer":     map[string]interface{}{"type": "string", "description": "Consumer name"},
						"description":  map[string]interface{}{"type": "string", "description": "Consumer description"},
						"filter":       map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Filter stream subjects"},
						"max_deliver":  map[string]interface{}{"type": "integer", "description": "Maximum delivery attempts"},
					},
					Required: []string{"account_name", "stream", "consumer"},
				},
			},
			Handler: c.consumerEditHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "consumer_rm",
				Description: "Remove a JetStream consumer",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"consumer":     map[string]interface{}{"type": "string", "description": "Consumer name"},
						"confirm":      map[string]interface{}{"type": "boolean", "description": "Must be true to delete the consumer"},
					},
					Required: []string{"account_name", "stream", "consumer", "confirm"},
				},
			},
			Handler: c.consumerRmHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "consumer_copy",
				Description: "Copy a JetStream consumer configuration",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"source":       map[string]interface{}{"type": "string", "description": "Source consumer name"},
						"destination":  map[string]interface{}{"type": "string", "description": "Destination consumer name"},
					},
					Required: []string{"account_name", "stream", "source", "destination"},
				},
			},
			Handler: c.consumerCopyHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "consumer_next",
				Description: "Fetch messages from a pull consumer",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"consumer":     map[string]interface{}{"type": "string", "description": "Consumer name"},
						"count":        map[string]interface{}{"type": "integer", "description": "Number of messages to fetch", "default": defaultConsumerNextCount},
						"wait":         map[string]interface{}{"type": "string", "description": "How long to wait for messages", "default": defaultConsumerWait, "examples": []string{"5s", "15s", "60s"}},
						"ack":          map[string]interface{}{"type": "boolean", "description": "Acknowledge received messages", "default": true},
						"raw":          map[string]interface{}{"type": "boolean", "description": "Show only the message payload", "default": false},
					},
					Required: []string{"account_name", "stream", "consumer"},
				},
			},
			Handler: c.consumerNextHandler(),
		},
	}
}

func (c *ConsumerTools) readTool(name, description string, required []string, handler server.ToolHandlerFunc) Tool {
	props := map[string]interface{}{
		"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
		"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
	}
	if name == "consumer_info" {
		props["consumer"] = map[string]interface{}{"type": "string", "description": "Consumer name"}
	}
	return Tool{
		Tool: mcp.Tool{
			Name:        name,
			Description: description,
			InputSchema: mcp.ToolInputSchema{
				Type:       "object",
				Properties: props,
				Required:   required,
			},
		},
		Handler: handler,
	}
}

func (c *ConsumerTools) consumerLsHandler() server.ToolHandlerFunc {
	return c.streamCommandHandler("consumer", "ls")
}

func (c *ConsumerTools) consumerReportHandler() server.ToolHandlerFunc {
	return c.streamCommandHandler("consumer", "report")
}

func (c *ConsumerTools) consumerInfoHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return c.runConsumerCommand(ctx, request, "info")
	}
}

func (c *ConsumerTools) streamCommandHandler(group, command string) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		executor, err := c.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, group, command, "--", stream)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (c *ConsumerTools) runConsumerCommand(ctx context.Context, request mcp.CallToolRequest, command string, extra ...string) (*mcp.CallToolResult, error) {
	argsMap := request.GetArguments()
	accountName, err := requiredStringFromArgs(argsMap, "account_name")
	if err != nil {
		return nil, err
	}
	stream, err := requiredCLIName(argsMap, "stream")
	if err != nil {
		return nil, err
	}
	consumer, err := requiredCLIName(argsMap, "consumer")
	if err != nil {
		return nil, err
	}
	executor, err := c.nats.GetExecutor(ctx, accountName)
	if err != nil {
		return nil, err
	}
	cliArgs := []string{"consumer", command}
	cliArgs = append(cliArgs, extra...)
	cliArgs = append(cliArgs, "--", stream, consumer)
	output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
	if err != nil {
		return nil, err
	}
	return mcp.NewToolResultText(output), nil
}

func (c *ConsumerTools) consumerAddHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		consumer, err := requiredCLIName(argsMap, "consumer")
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"consumer", "add", "--defaults"}
		pull := true
		if _, ok := argsMap["pull"]; ok {
			pull, err = boolFromArgs(argsMap, "pull")
			if err != nil {
				return nil, err
			}
		}
		if pull {
			cliArgs = append(cliArgs, "--pull")
		} else if target, ok := stringFromArgs(argsMap, "target"); !ok || target == "" {
			return nil, fmt.Errorf("target is required when pull is false")
		}
		if filters, err := stringSliceFromArgs(argsMap, "filter"); err != nil {
			return nil, err
		} else if err := rejectFlagLikeValues("filter", filters); err != nil {
			return nil, err
		} else {
			for _, filter := range filters {
				cliArgs = append(cliArgs, "--filter="+filter)
			}
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "ack", "--ack")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "deliver", "--deliver")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "description", "--description")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "target", "--target")
		if err != nil {
			return nil, err
		}
		cliArgs = append(cliArgs, "--", stream, consumer)

		executor, err := c.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (c *ConsumerTools) consumerEditHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		consumer, err := requiredCLIName(argsMap, "consumer")
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"consumer", "edit", "--force"}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "description", "--description")
		if err != nil {
			return nil, err
		}
		if filters, err := stringSliceFromArgs(argsMap, "filter"); err != nil {
			return nil, err
		} else if err := rejectFlagLikeValues("filter", filters); err != nil {
			return nil, err
		} else {
			for _, filter := range filters {
				cliArgs = append(cliArgs, "--filter="+filter)
			}
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "max_deliver", "--max-deliver", 1)
		if err != nil {
			return nil, err
		}
		cliArgs = append(cliArgs, "--", stream, consumer)

		executor, err := c.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (c *ConsumerTools) consumerRmHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := requireConfirm(request.GetArguments()); err != nil {
			return nil, err
		}
		return c.runConsumerCommand(ctx, request, "rm", "--force")
	}
}

func (c *ConsumerTools) consumerCopyHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		source, err := requiredCLIName(argsMap, "source")
		if err != nil {
			return nil, err
		}
		destination, err := requiredCLIName(argsMap, "destination")
		if err != nil {
			return nil, err
		}
		executor, err := c.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, "consumer", "copy", "--", stream, source, destination)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (c *ConsumerTools) consumerNextHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		consumer, err := requiredCLIName(argsMap, "consumer")
		if err != nil {
			return nil, err
		}
		count, err := intFromArgs(argsMap, "count", defaultConsumerNextCount)
		if err != nil {
			return nil, err
		}
		count, err = clampCount(count, defaultConsumerNextCount, maxConsumerNextCount)
		if err != nil {
			return nil, err
		}
		wait, err := durationFromArgs(argsMap, "wait", defaultConsumerWait, common.MaxWatchTimeout)
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"consumer", "next", "--count", fmt.Sprintf("%d", count), "--timeout", wait.String()}
		ack := true
		if _, ok := argsMap["ack"]; ok {
			ack, err = boolFromArgs(argsMap, "ack")
			if err != nil {
				return nil, err
			}
		}
		if !ack {
			cliArgs = append(cliArgs, "--no-ack")
		}
		raw, err := boolFromArgs(argsMap, "raw")
		if err != nil {
			return nil, err
		}
		if raw {
			cliArgs = append(cliArgs, "--raw")
		}
		cliArgs = append(cliArgs, "--", stream, consumer)

		executor, err := c.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, wait, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}
