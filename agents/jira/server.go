package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func buildServer(client *jiraClient) *server.MCPServer {
	s := server.NewMCPServer("jira-agent", "1.0.0")

	s.AddTool(mcp.NewTool("list_issues",
		mcp.WithDescription("List Jira issues assigned to the current user updated within a date range"),
		mcp.WithString("since", mcp.Required(), mcp.Description("Start date inclusive, ISO format YYYY-MM-DD")),
		mcp.WithString("until", mcp.Required(), mcp.Description("End date inclusive, ISO format YYYY-MM-DD")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		since := req.GetString("since", "")
		until := req.GetString("until", "")
		if since == "" || until == "" {
			return mcp.NewToolResultError("since and until are required"), nil
		}
		issues, err := client.listIssuesSince("currentUser()", since, until)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(formatIssues(issues)), nil
	})

	s.AddTool(mcp.NewTool("list_initiative_epics",
		mcp.WithDescription("List all Epics under a given Jira Initiative key"),
		mcp.WithString("initiative_key", mcp.Required(), mcp.Description("The Jira issue key of the Initiative")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key := req.GetString("initiative_key", "")
		epics, err := client.listEpicsForInitiative(key)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(formatIssues(epics)), nil
	})

	s.AddTool(mcp.NewTool("list_issues_for_epics",
		mcp.WithDescription("List issues under given Epic keys updated in the last 7 days"),
		mcp.WithString("epic_keys", mcp.Required(), mcp.Description("Comma-separated Epic keys")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw := req.GetString("epic_keys", "")
		keys := strings.Split(raw, ",")
		issues, err := client.listIssuesForEpics(keys)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(formatIssues(issues)), nil
	})

	return s
}

func formatIssues(issues []jiraIssue) string {
	if len(issues) == 0 {
		return "No issues found."
	}
	var sb strings.Builder
	for _, i := range issues {
		sb.WriteString(fmt.Sprintf("- [%s] %s (Status: %s, Updated: %s)\n",
			i.Key, i.Summary, i.Status, i.Updated))
	}
	return sb.String()
}

func getEnvOrDie(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "missing required env var: %s\n", key)
		os.Exit(1)
	}
	return v
}
