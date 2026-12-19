package tools

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/sinadarbouy/mcp-nats/tools/common"
)

// MicroTools represents NATS micro service discovery tools.
type MicroTools struct {
	nats *NATSServerTools
}

// NewMicroTools creates a new MicroTools instance.
func NewMicroTools(nats *NATSServerTools) *MicroTools {
	return &MicroTools{nats: nats}
}

func (m *MicroTools) isAccountNameRequired() bool {
	return common.IsAccountNameRequired()
}

// GetTools implements the ToolCategory interface.
func (m *MicroTools) GetTools() []Tool {
	needsAccountName := m.isAccountNameRequired()
	accountProp := map[string]interface{}{
		"type":        "string",
		"description": "The NATS account to use (required for credentials-based authentication)",
	}

	listProps := map[string]interface{}{
		"service": map[string]interface{}{"type": "string", "description": "Optional service name to list"},
	}
	infoProps := map[string]interface{}{
		"service": map[string]interface{}{"type": "string", "description": "Service name"},
		"id":      map[string]interface{}{"type": "string", "description": "Optional service instance ID"},
	}
	if needsAccountName {
		listProps["account_name"] = accountProp
		infoProps["account_name"] = accountProp
	}

	listRequired := []string{}
	infoRequired := []string{"service"}
	if needsAccountName {
		listRequired = []string{"account_name"}
		infoRequired = []string{"account_name", "service"}
	}

	return []Tool{
		{
			Tool: mcp.Tool{
				Name:        "micro_list",
				Description: "List known NATS micro services",
				InputSchema: mcp.ToolInputSchema{Type: "object", Properties: listProps, Required: listRequired},
			},
			Handler: m.microListHandler(),
		},
		{
			Tool: mcp.Tool{
				Name:        "micro_info",
				Description: "Show NATS micro service information",
				InputSchema: mcp.ToolInputSchema{Type: "object", Properties: infoProps, Required: infoRequired},
			},
			Handler: m.microServiceHandler("info", true),
		},
		{
			Tool: mcp.Tool{
				Name:        "micro_stats",
				Description: "Report NATS micro service statistics",
				InputSchema: mcp.ToolInputSchema{Type: "object", Properties: infoProps, Required: infoRequired},
			},
			Handler: m.microServiceHandler("stats", true),
		},
		{
			Tool: mcp.Tool{
				Name:        "micro_ping",
				Description: "Ping NATS micro services",
				InputSchema: mcp.ToolInputSchema{Type: "object", Properties: listProps, Required: listRequired},
			},
			Handler: m.microPingHandler(),
		},
	}
}

func (m *MicroTools) microListHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := common.DetermineAccountName(argsMap)
		if err != nil {
			return nil, err
		}
		executor, err := m.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		cliArgs := []string{"micro", "list", "--json"}
		if service, ok := stringFromArgs(argsMap, "service"); ok && service != "" {
			if err := rejectFlagLike("service", service); err != nil {
				return nil, err
			}
			cliArgs = append(cliArgs, "--", service)
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (m *MicroTools) microPingHandler() server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := common.DetermineAccountName(argsMap)
		if err != nil {
			return nil, err
		}
		executor, err := m.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		cliArgs := []string{"micro", "ping"}
		if service, ok := stringFromArgs(argsMap, "service"); ok && service != "" {
			if err := rejectFlagLike("service", service); err != nil {
				return nil, err
			}
			cliArgs = append(cliArgs, "--", service)
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}

func (m *MicroTools) microServiceHandler(command string, jsonOutput bool) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		argsMap := request.GetArguments()
		accountName, err := common.DetermineAccountName(argsMap)
		if err != nil {
			return nil, err
		}
		service, err := requiredCLIName(argsMap, "service")
		if err != nil {
			return nil, err
		}
		executor, err := m.nats.GetExecutor(ctx, accountName)
		if err != nil {
			return nil, err
		}
		cliArgs := []string{"micro", command}
		if jsonOutput {
			cliArgs = append(cliArgs, "--json")
		}
		cliArgs = append(cliArgs, "--", service)
		if id, ok := stringFromArgs(argsMap, "id"); ok && id != "" {
			if err := rejectFlagLike("id", id); err != nil {
				return nil, err
			}
			cliArgs = append(cliArgs, id)
		}
		output, err := executor.ExecuteTimeout(ctx, common.MaxWatchTimeout, cliArgs...)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(output), nil
	}
}
