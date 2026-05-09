package main

import "github.com/mark3labs/mcp-go/server"

func main() {
	baseURL := getEnvOrDie("JIRA_BASE_URL")
	email := getEnvOrDie("JIRA_EMAIL")
	token := getEnvOrDie("JIRA_TOKEN")

	client := newJiraClient(baseURL, email, token)
	s := buildServer(client)
	server.ServeStdio(s)
}
