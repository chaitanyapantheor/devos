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
		mcp.WithDescription("List pull requests authored by the current user within a date range"),
		mcp.WithString("since", mcp.Required(), mcp.Description("Start date inclusive, ISO format YYYY-MM-DD")),
		mcp.WithString("until", mcp.Required(), mcp.Description("End date inclusive, ISO format YYYY-MM-DD")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		since := req.GetString("since", "")
		until := req.GetString("until", "")
		if since == "" || until == "" {
			return mcp.NewToolResultError("since and until are required"), nil
		}
		prs, err := client.listMyPRs(since, until)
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
