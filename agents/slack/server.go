package main

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func buildServer(client *slackClient) *server.MCPServer {
	s := server.NewMCPServer("slack-agent", "1.0.0")

	s.AddTool(mcp.NewTool("post_message",
		mcp.WithDescription("Post a message to a Slack channel"),
		mcp.WithString("channel", mcp.Required(), mcp.Description("Slack channel e.g. #standup")),
		mcp.WithString("text", mcp.Required(), mcp.Description("Message text (markdown supported)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		channel := req.GetString("channel", "")
		text := req.GetString("text", "")
		if channel == "" || text == "" {
			return mcp.NewToolResultError("channel and text are required"), nil
		}
		if err := client.postMessage(channel, text); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText("Message posted successfully."), nil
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
