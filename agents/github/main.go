package main

import "github.com/mark3labs/mcp-go/server"

func main() {
	token := getEnvOrDie("GITHUB_TOKEN")
	client := newGitHubClient(token, "")
	s := buildServer(client)
	server.ServeStdio(s)
}
