package main

import "github.com/mark3labs/mcp-go/server"

func main() {
	token := getEnvOrDie("SLACK_TOKEN")
	client := newSlackClient(token, "")
	s := buildServer(client)
	server.ServeStdio(s)
}
