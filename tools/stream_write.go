package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

func (s *StreamTools) writeTools() []Tool {
	return []Tool{
		{
			Tool: mcp.Tool{
				Name:        "stream_add",
				Description: "Create a new JetStream stream",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"subjects":     map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Subjects consumed by the stream"},
						"description":  map[string]interface{}{"type": "string", "description": "Stream description"},
						"storage":      map[string]interface{}{"type": "string", "description": "Storage backend: file or memory"},
						"retention":    map[string]interface{}{"type": "string", "description": "Retention policy: limits, interest, or work"},
						"replicas":     map[string]interface{}{"type": "integer", "description": "Number of replicas"},
						"max_msgs":     map[string]interface{}{"type": "integer", "description": "Maximum number of messages to keep"},
						"max_bytes":    map[string]interface{}{"type": "integer", "description": "Maximum bytes to keep"},
						"max_age":      map[string]interface{}{"type": "string", "description": "Maximum age of messages to keep"},
					},
					Required: []string{"account_name", "stream", "subjects"},
				},
			},
			Handler: s.streamAddHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "stream_edit",
				Description: "Edit an existing JetStream stream",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"subjects":     map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Subjects consumed by the stream"},
						"description":  map[string]interface{}{"type": "string", "description": "Stream description"},
						"replicas":     map[string]interface{}{"type": "integer", "description": "Number of replicas"},
						"max_msgs":     map[string]interface{}{"type": "integer", "description": "Maximum number of messages to keep"},
						"max_bytes":    map[string]interface{}{"type": "integer", "description": "Maximum bytes to keep"},
						"max_age":      map[string]interface{}{"type": "string", "description": "Maximum age of messages to keep"},
					},
					Required: []string{"account_name", "stream"},
				},
			},
			Handler: s.streamEditHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "stream_rm",
				Description: "Remove a JetStream stream",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"confirm":      map[string]interface{}{"type": "boolean", "description": "Must be true to delete the stream"},
					},
					Required: []string{"account_name", "stream", "confirm"},
				},
			},
			Handler: s.streamRmHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "stream_purge",
				Description: "Purge messages from a JetStream stream without deleting it",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"subject":      map[string]interface{}{"type": "string", "description": "Limit the purge to a specific subject"},
						"confirm":      map[string]interface{}{"type": "boolean", "description": "Must be true to purge the stream"},
					},
					Required: []string{"account_name", "stream", "confirm"},
				},
			},
			Handler: s.streamPurgeHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "stream_seal",
				Description: "Seal a JetStream stream to prevent further updates",
				InputSchema: mcp.ToolInputSchema{
					Type: "object",
					Properties: map[string]interface{}{
						"account_name": map[string]interface{}{"type": "string", "description": "The NATS account to use"},
						"stream":       map[string]interface{}{"type": "string", "description": "Stream name"},
						"confirm":      map[string]interface{}{"type": "boolean", "description": "Must be true to seal the stream"},
					},
					Required: []string{"account_name", "stream", "confirm"},
				},
			},
			Handler: s.streamSealHandler(),
		},
	}
}

func (s *StreamTools) streamAddHandler() server.ToolHandlerFunc {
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
		subjects, err := subjectsFromArgs(argsMap)
		if err != nil {
			return nil, err
		}

		executor, err := s.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"stream", "add", "--defaults"}
		for _, subject := range subjects {
			cliArgs = append(cliArgs, "--subjects="+subject)
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "description", "--description")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "storage", "--storage")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "retention", "--retention")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "max_age", "--max-age")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "replicas", "--replicas", 1)
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "max_msgs", "--max-msgs", 0)
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "max_bytes", "--max-bytes", 0)
		if err != nil {
			return nil, err
		}
		cliArgs = append(cliArgs, "--", stream)

		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (s *StreamTools) streamEditHandler() server.ToolHandlerFunc {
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

		executor, err := s.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}

		cliArgs := []string{"stream", "edit", "--force", "--no-interactive"}
		if subjects, err := stringSliceFromArgs(argsMap, "subjects"); err != nil {
			return nil, err
		} else if err := rejectFlagLikeValues("subjects", subjects); err != nil {
			return nil, err
		} else {
			for _, subject := range subjects {
				cliArgs = append(cliArgs, "--subjects="+subject)
			}
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "description", "--description")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "max_age", "--max-age")
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "replicas", "--replicas", 1)
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "max_msgs", "--max-msgs", 0)
		if err != nil {
			return nil, err
		}
		cliArgs, err = appendOptionalIntFlag(cliArgs, argsMap, "max_bytes", "--max-bytes", 0)
		if err != nil {
			return nil, err
		}
		cliArgs = append(cliArgs, "--", stream)

		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (s *StreamTools) streamRmHandler() server.ToolHandlerFunc {
	return s.confirmedStreamHandler("stream", "rm")
}

func (s *StreamTools) streamPurgeHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		if err := requireConfirm(argsMap); err != nil {
			return nil, err
		}
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		executor, err := s.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		cliArgs := []string{"stream", "purge", "--force"}
		cliArgs, err = appendOptionalStringFlag(cliArgs, argsMap, "subject", "--subject")
		if err != nil {
			return nil, err
		}
		cliArgs = append(cliArgs, "--", stream)
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (s *StreamTools) streamSealHandler() server.ToolHandlerFunc {
	return s.confirmedStreamHandler("stream", "seal")
}

func (s *StreamTools) confirmedStreamHandler(group, command string) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		if err := requireConfirm(argsMap); err != nil {
			return nil, err
		}
		accountName, err := requiredStringFromArgs(argsMap, "account_name")
		if err != nil {
			return nil, err
		}
		stream, err := requiredCLIName(argsMap, "stream")
		if err != nil {
			return nil, err
		}
		executor, err := s.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, group, command, "--force", "--", stream)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}
