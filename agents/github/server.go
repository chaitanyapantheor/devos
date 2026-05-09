package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func buildServer(client *ghClient) *server.MCPServer {
	s := server.NewMCPServer("github-agent", "1.0.0")

	s.AddTool(mcp.NewTool("list_prs",
		mcp.WithDescription("List pull requests authored by the current user"),
		mcp.WithString("window", mcp.Required(), mcp.Description("Time window: '24h' or '7d'")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		window := req.GetString("window", "24h")
		prs, err := client.listMyPRs(window)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if len(prs) == 0 {
			return mcp.NewToolResultText("No pull requests found."), nil
		}
		var sb strings.Builder
		for _, pr := range prs {
			sb.WriteString(fmt.Sprintf("- PR #%d: %s (%s) %s\n", pr.Number, pr.Title, pr.State, pr.URL))
		}
		return mcp.NewToolResultText(sb.String()), nil
	})

	return s
}

func getEnvOrDie(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "missing required env var: %s\n", key)
		os.Exit(1)
	}
	return v
}
