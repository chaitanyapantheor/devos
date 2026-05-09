package mcp

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	mcpclient "github.com/mark3labs/mcp-go/client"
	mcptype "github.com/mark3labs/mcp-go/mcp"
)

// ToolCallRequest describes a tool call to a specific agent binary.
type ToolCallRequest struct {
	AgentBinary string
	AgentArgs   []string
	Tool        string
	Args        map[string]any
}

// ToolCallResult holds the text output of a tool call.
type ToolCallResult struct {
	Content string
	IsError bool
}

// Host manages connections to MCP agent processes.
type Host struct{}

// NewHost creates a new Host instance.
func NewHost() *Host { return &Host{} }

// CallTool spawns the agent binary, calls the named tool, and returns the result.
func (h *Host) CallTool(ctx context.Context, req ToolCallRequest) (*ToolCallResult, error) {
	c, err := mcpclient.NewStdioMCPClient(req.AgentBinary, nil, req.AgentArgs...)
	if err != nil {
		return nil, fmt.Errorf("mcp client: %w", err)
	}
	defer c.Close()

	if _, err := c.Initialize(ctx, mcptype.InitializeRequest{}); err != nil {
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}

	result, err := c.CallTool(ctx, mcptype.CallToolRequest{
		Params: mcptype.CallToolParams{
			Name:      req.Tool,
			Arguments: req.Args,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("mcp call tool %s: %w", req.Tool, err)
	}

	var sb strings.Builder
	for _, item := range result.Content {
		if t, ok := mcptype.AsTextContent(item); ok {
			sb.WriteString(t.Text)
		}
	}
	return &ToolCallResult{Content: sb.String(), IsError: result.IsError}, nil
}

// BuildCallToolRequest is a helper for tests and internal use.
func BuildCallToolRequest(tool string, args map[string]any) *mcptype.CallToolRequest {
	return &mcptype.CallToolRequest{
		Params: mcptype.CallToolParams{
			Name:      tool,
			Arguments: args,
		},
	}
}

// SpawnAgent starts an agent binary as a background subprocess.
func SpawnAgent(binary string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(binary, args...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("spawn agent %s: %w", binary, err)
	}
	return cmd, nil
}
