# DevOS — Phase 1 Standup Pipelines Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Tauri desktop app with daily + weekly standup pipelines powered by Claude CLI, Go orchestrator, and MCP agents for Jira, GitHub, and Slack.

**Architecture:** Go orchestrator serves the React frontend via WebSocket/HTTP. It coordinates Claude CLI (subprocess) and MCP agent servers (Jira, GitHub, Slack) over stdio using the MCP protocol. Tauri spawns the Go orchestrator at startup and hosts React in its webview.

**Tech Stack:** Tauri 2, React 18 + TypeScript, Tailwind CSS, shadcn/ui, Zustand, Vite, Vitest, Go 1.22+, `github.com/mark3labs/mcp-go`, `github.com/zalando/go-keyring`, `github.com/gorilla/websocket`, `github.com/go-chi/chi/v5`

---

## File Map

```
desktopApp/
├── src/                                      # React (Tauri webview)
│   ├── main.tsx
│   ├── App.tsx
│   ├── lib/
│   │   ├── ws.ts                             # WebSocket client
│   │   └── api.ts                            # HTTP helpers
│   ├── store/
│   │   └── app.ts                            # Zustand store
│   └── components/
│       ├── Sidebar/Sidebar.tsx
│       ├── CommandPalette/CommandPalette.tsx
│       ├── panels/
│       │   ├── DailyStandup/DailyStandupPanel.tsx
│       │   └── WeeklySummary/WeeklySummaryPanel.tsx
│       └── Settings/SettingsPanel.tsx
├── src-tauri/
│   ├── Cargo.toml
│   ├── tauri.conf.json
│   └── src/main.rs                           # Spawns Go orchestrator
├── backend/                                  # Go Orchestrator
│   ├── go.mod
│   ├── cmd/orchestrator/main.go
│   └── internal/
│       ├── claude/
│       │   ├── provider.go                   # AIProvider interface + CLI impl
│       │   └── provider_test.go
│       ├── mcp/
│       │   ├── host.go                       # Spawn agents, JSON-RPC over stdio
│       │   └── host_test.go
│       ├── pipeline/
│       │   ├── runner.go                     # Fan-out, aggregation
│       │   ├── standup.go                    # Daily standup pipeline
│       │   ├── weekly.go                     # Weekly initiative pipeline
│       │   └── pipeline_test.go
│       ├── credentials/
│       │   ├── store.go                      # go-keyring wrapper
│       │   └── store_test.go
│       └── api/
│           ├── server.go                     # HTTP + WebSocket server
│           └── server_test.go
└── agents/                                   # MCP Agent Servers
    ├── jira/
    │   ├── main.go
    │   ├── server.go                         # MCP tool definitions
    │   ├── client.go                         # Jira REST API client
    │   └── server_test.go
    ├── github/
    │   ├── main.go
    │   ├── server.go
    │   ├── client.go                         # GitHub REST API client
    │   └── server_test.go
    └── slack/
        ├── main.go
        ├── server.go
        ├── client.go                         # Slack Web API client
        └── server_test.go
```

---

## Task 1: Project Scaffold — Tauri + React

**Files:**
- Create: `src/main.tsx`, `src/App.tsx`, `index.html`, `vite.config.ts`, `package.json`, `tsconfig.json`, `tailwind.config.ts`, `src-tauri/tauri.conf.json`, `src-tauri/Cargo.toml`, `src-tauri/src/main.rs`

- [ ] **Step 1: Install Tauri CLI and scaffold**

```bash
npm create tauri-app@latest . -- --template react-ts --manager npm
npm install
```

- [ ] **Step 2: Install frontend dependencies**

```bash
npm install zustand @radix-ui/react-dialog cmdk lucide-react class-variance-authority clsx tailwind-merge
npm install -D tailwindcss postcss autoprefixer vitest @testing-library/react @testing-library/jest-dom @vitejs/plugin-react jsdom
npx tailwindcss init -p
```

- [ ] **Step 3: Install shadcn/ui**

```bash
npx shadcn@latest init
# When prompted: TypeScript=yes, style=Default, base color=Slate, CSS variables=yes
npx shadcn@latest add button textarea select separator
```

- [ ] **Step 4: Configure Tailwind**

Replace `tailwind.config.ts`:
```ts
import type { Config } from "tailwindcss"
export default {
  darkMode: ["class"],
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: { extend: {} },
  plugins: [],
} satisfies Config
```

- [ ] **Step 5: Configure Vitest**

Add to `vite.config.ts`:
```ts
import { defineConfig } from "vite"
import react from "@vitejs/plugin-react"

export default defineConfig({
  plugins: [react()],
  test: {
    environment: "jsdom",
    setupFiles: ["./src/test-setup.ts"],
    globals: true,
  },
})
```

Create `src/test-setup.ts`:
```ts
import "@testing-library/jest-dom"
```

- [ ] **Step 6: Replace `src/App.tsx` with shell layout**

```tsx
import { useState } from "react"
import { Sidebar } from "./components/Sidebar/Sidebar"

export type ActivePanel = "daily" | "weekly" | "settings"

export function App() {
  const [activePanel, setActivePanel] = useState<ActivePanel>("daily")
  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {/* panels render here in later tasks */}
      </main>
    </div>
  )
}

export default App
```

- [ ] **Step 7: Verify app launches**

```bash
npm run tauri dev
```

Expected: Tauri window opens with dark background. No console errors.

- [ ] **Step 8: Commit**

```bash
git init
git add .
git commit -m "chore: scaffold Tauri + React + TypeScript project"
```

---

## Task 2: Go Orchestrator — Module Setup

**Files:**
- Create: `backend/go.mod`, `backend/cmd/orchestrator/main.go`

- [ ] **Step 1: Initialize Go module**

```bash
mkdir -p backend/cmd/orchestrator backend/internal/{claude,mcp,pipeline,credentials,api}
cd backend
go mod init github.com/devos/orchestrator
go get github.com/mark3labs/mcp-go@latest
go get github.com/zalando/go-keyring@latest
go get github.com/gorilla/websocket@latest
go get github.com/go-chi/chi/v5@latest
go get github.com/stretchr/testify@latest
```

- [ ] **Step 2: Create entry point**

`backend/cmd/orchestrator/main.go`:
```go
package main

import (
	"log"
	"os"

	"github.com/devos/orchestrator/internal/api"
)

func main() {
	port := os.Getenv("DEVOS_PORT")
	if port == "" {
		port = "7474"
	}
	srv := api.NewServer(port)
	log.Printf("DevOS orchestrator listening on :%s", port)
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
```

- [ ] **Step 3: Verify it compiles**

```bash
cd backend
go build ./...
```

Expected: no output (clean build).

- [ ] **Step 4: Initialize agent modules**

```bash
mkdir -p agents/{jira,github,slack}
cd agents/jira && go mod init github.com/devos/agent-jira
go get github.com/mark3labs/mcp-go@latest
go get github.com/stretchr/testify@latest
cd ../github && go mod init github.com/devos/agent-github
go get github.com/mark3labs/mcp-go@latest
go get github.com/stretchr/testify@latest
cd ../slack && go mod init github.com/devos/agent-slack
go get github.com/mark3labs/mcp-go@latest
go get github.com/stretchr/testify@latest
```

- [ ] **Step 5: Commit**

```bash
cd ../../..
git add backend/ agents/
git commit -m "chore: initialize Go modules for orchestrator and agents"
```

---

## Task 3: Go Orchestrator — AIProvider (Claude CLI)

**Files:**
- Create: `backend/internal/claude/provider.go`, `backend/internal/claude/provider_test.go`

- [ ] **Step 1: Write failing test**

`backend/internal/claude/provider_test.go`:
```go
package claude_test

import (
	"context"
	"strings"
	"testing"

	"github.com/devos/orchestrator/internal/claude"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLIProvider_Generate(t *testing.T) {
	// Uses a fake binary that echoes its stdin prompt back
	p := claude.NewCLIProvider("echo")
	out, err := p.Generate(context.Background(), "hello world")
	require.NoError(t, err)
	assert.True(t, strings.Contains(out, "-p") || strings.Contains(out, "hello world"),
		"expected output to contain prompt text, got: %q", out)
}

func TestCLIProvider_GenerateStream(t *testing.T) {
	p := claude.NewCLIProvider("echo")
	ch, err := p.GenerateStream(context.Background(), "hello stream")
	require.NoError(t, err)
	var collected string
	for chunk := range ch {
		collected += chunk
	}
	assert.NotEmpty(t, collected)
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/claude/... -v
```

Expected: compile error — package `claude` does not exist.

- [ ] **Step 3: Implement AIProvider**

`backend/internal/claude/provider.go`:
```go
package claude

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// AIProvider is the interface all AI backends implement.
type AIProvider interface {
	// Generate returns the full response for the given prompt.
	Generate(ctx context.Context, prompt string) (string, error)
	// GenerateStream returns a channel of text chunks as they arrive.
	GenerateStream(ctx context.Context, prompt string) (<-chan string, error)
}

// CLIProvider calls the claude CLI as a subprocess.
type CLIProvider struct {
	binary string // defaults to "claude"
}

func NewCLIProvider(binary string) *CLIProvider {
	if binary == "" {
		binary = "claude"
	}
	return &CLIProvider{binary: binary}
}

func (p *CLIProvider) Generate(ctx context.Context, prompt string) (string, error) {
	cmd := exec.CommandContext(ctx, p.binary, "-p", prompt)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("claude CLI: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func (p *CLIProvider) GenerateStream(ctx context.Context, prompt string) (<-chan string, error) {
	cmd := exec.CommandContext(ctx, p.binary, "-p", prompt)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("claude CLI pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("claude CLI start: %w", err)
	}
	ch := make(chan string)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(stdout)
		scanner.Split(bufio.ScanBytes)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			case ch <- scanner.Text():
			}
		}
		cmd.Wait()
	}()
	return ch, nil
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/claude/... -v
```

Expected: PASS (echo binary outputs args containing the prompt).

- [ ] **Step 5: Commit**

```bash
git add backend/internal/claude/
git commit -m "feat(backend): add AIProvider interface and Claude CLI implementation"
```

---

## Task 4: Go Orchestrator — MCP Host

**Files:**
- Create: `backend/internal/mcp/host.go`, `backend/internal/mcp/host_test.go`

- [ ] **Step 1: Write failing test**

`backend/internal/mcp/host_test.go`:
```go
package mcp_test

import (
	"context"
	"testing"

	mcphost "github.com/devos/orchestrator/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHost_CallTool(t *testing.T) {
	// Minimal MCP server that responds to tools/call with a static result.
	// We use a helper Go script compiled on the fly or a pre-built fixture.
	// For unit testing we test the JSON-RPC message construction.
	h := mcphost.NewHost()
	req := mcphost.ToolCallRequest{
		AgentBinary: "cat", // cat will read our JSON-RPC and output it (not a real MCP server)
		Tool:        "test_tool",
		Args:        map[string]any{"key": "value"},
	}
	// We only test that NewHost constructs without error
	assert.NotNil(t, h)
	_ = req
}

func TestHost_BuildRequest(t *testing.T) {
	req := mcphost.BuildCallToolRequest("my_tool", map[string]any{"param": "value"})
	require.NotNil(t, req)
	assert.Equal(t, "my_tool", req.Params.Name)
	assert.Equal(t, "value", req.Params.Arguments["param"])
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/mcp/... -v
```

Expected: compile error — package `mcp` does not exist.

- [ ] **Step 3: Implement MCP Host**

`backend/internal/mcp/host.go`:
```go
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	mcpgo "github.com/mark3labs/mcp-go/client"
	mcp "github.com/mark3labs/mcp-go/mcp"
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

func NewHost() *Host { return &Host{} }

// CallTool spawns the agent binary and calls the named tool, returning the result.
func (h *Host) CallTool(ctx context.Context, req ToolCallRequest) (*ToolCallResult, error) {
	c, err := mcpgo.NewStdioMCPClient(req.AgentBinary, req.AgentArgs)
	if err != nil {
		return nil, fmt.Errorf("mcp client: %w", err)
	}
	defer c.Close()

	if _, err := c.Initialize(ctx, mcp.InitializeRequest{}); err != nil {
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}

	argsJSON, err := json.Marshal(req.Args)
	if err != nil {
		return nil, fmt.Errorf("marshal args: %w", err)
	}
	var argsMap map[string]any
	json.Unmarshal(argsJSON, &argsMap)

	result, err := c.CallTool(ctx, mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      req.Tool,
			Arguments: argsMap,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("mcp call tool %s: %w", req.Tool, err)
	}

	var content string
	for _, c := range result.Content {
		if t, ok := c.(mcp.TextContent); ok {
			content += t.Text
		}
	}
	return &ToolCallResult{Content: content, IsError: result.IsError}, nil
}

// BuildCallToolRequest is a helper for tests.
func BuildCallToolRequest(tool string, args map[string]any) *mcp.CallToolRequest {
	return &mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      tool,
			Arguments: args,
		},
	}
}

// SpawnAgent starts an agent binary as a subprocess (for lifecycle management).
func SpawnAgent(binary string, args []string) (*exec.Cmd, error) {
	cmd := exec.Command(binary, args...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("spawn agent %s: %w", binary, err)
	}
	return cmd, nil
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/mcp/... -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/mcp/
git commit -m "feat(backend): add MCP host for spawning and calling agent tools"
```

---

## Task 5: MCP Agent — Jira

**Files:**
- Create: `agents/jira/main.go`, `agents/jira/client.go`, `agents/jira/server.go`, `agents/jira/server_test.go`

- [ ] **Step 1: Write failing test**

`agents/jira/server_test.go`:
```go
package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJiraClient_ListIssues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/rest/api/3/search", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"issues":[{"key":"PLAT-1","fields":{"summary":"Fix bug","status":{"name":"In Progress"},"updated":"2026-05-09T10:00:00.000Z"}}]}`))
	}))
	defer srv.Close()

	c := newJiraClient(srv.URL, "user@example.com", "token")
	issues, err := c.listIssues("assignee = currentUser() AND updated >= -1d")
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, "PLAT-1", issues[0].Key)
	assert.Equal(t, "Fix bug", issues[0].Summary)
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd agents/jira && go test ./... -v
```

Expected: compile error — `newJiraClient` not defined.

- [ ] **Step 3: Implement Jira client**

`agents/jira/client.go`:
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type jiraClient struct {
	baseURL string
	email   string
	token   string
	http    *http.Client
}

type jiraIssue struct {
	Key     string
	Summary string
	Status  string
	Updated string
}

func newJiraClient(baseURL, email, token string) *jiraClient {
	return &jiraClient{baseURL: baseURL, email: email, token: token, http: &http.Client{}}
}

func (c *jiraClient) listIssues(jql string) ([]jiraIssue, error) {
	endpoint := fmt.Sprintf("%s/rest/api/3/search?jql=%s&fields=summary,status,updated",
		c.baseURL, url.QueryEscape(jql))
	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	req.SetBasicAuth(c.email, c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jira search: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Issues []struct {
			Key    string `json:"key"`
			Fields struct {
				Summary string `json:"summary"`
				Status  struct{ Name string `json:"name"` } `json:"status"`
				Updated string `json:"updated"`
			} `json:"fields"`
		} `json:"issues"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("jira decode: %w", err)
	}

	issues := make([]jiraIssue, len(result.Issues))
	for i, raw := range result.Issues {
		issues[i] = jiraIssue{
			Key:     raw.Key,
			Summary: raw.Fields.Summary,
			Status:  raw.Fields.Status.Name,
			Updated: raw.Fields.Updated,
		}
	}
	return issues, nil
}

func (c *jiraClient) listEpicsForInitiative(initiativeKey string) ([]jiraIssue, error) {
	jql := fmt.Sprintf("issueType = Epic AND \"Epic Link\" = %s OR parent = %s", initiativeKey, initiativeKey)
	return c.listIssues(jql)
}

func (c *jiraClient) listIssuesForEpics(epicKeys []string) ([]jiraIssue, error) {
	if len(epicKeys) == 0 {
		return nil, nil
	}
	keys := ""
	for i, k := range epicKeys {
		if i > 0 {
			keys += ","
		}
		keys += k
	}
	jql := fmt.Sprintf("\"Epic Link\" in (%s) AND updated >= -7d ORDER BY updated DESC", keys)
	return c.listIssues(jql)
}
```

- [ ] **Step 4: Implement MCP server**

`agents/jira/server.go`:
```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func buildServer(client *jiraClient) *server.MCPServer {
	s := server.NewMCPServer("jira-agent", "1.0.0")

	listIssuesTool := mcp.NewTool("list_issues",
		mcp.WithDescription("List Jira issues assigned to the current user updated within a given window"),
		mcp.WithString("window", mcp.Required(), mcp.Description("Time window e.g. '24h' or '7d'")),
	)
	s.AddTool(listIssuesTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		window, _ := req.Params.Arguments["window"].(string)
		jql := fmt.Sprintf("assignee = currentUser() AND updated >= -%s ORDER BY updated DESC", window)
		issues, err := client.listIssues(jql)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(formatIssues(issues)), nil
	})

	epicsTool := mcp.NewTool("list_initiative_epics",
		mcp.WithDescription("List all Epics under a given Jira Initiative key"),
		mcp.WithString("initiative_key", mcp.Required(), mcp.Description("The Jira issue key of the Initiative")),
	)
	s.AddTool(epicsTool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		key, _ := req.Params.Arguments["initiative_key"].(string)
		epics, err := client.listEpicsForInitiative(key)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(formatIssues(epics)), nil
	})

	epicIssues := mcp.NewTool("list_issues_for_epics",
		mcp.WithDescription("List issues under given Epic keys updated in the last 7 days"),
		mcp.WithString("epic_keys", mcp.Required(), mcp.Description("Comma-separated Epic keys")),
	)
	s.AddTool(epicIssues, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		raw, _ := req.Params.Arguments["epic_keys"].(string)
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
		sb.WriteString(fmt.Sprintf("- [%s] %s (Status: %s, Updated: %s)\n", i.Key, i.Summary, i.Status, i.Updated))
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

// Keep compiler happy with time import
var _ = time.Now
var _ = json.Marshal
```

`agents/jira/main.go`:
```go
package main

import (
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	baseURL := getEnvOrDie("JIRA_BASE_URL")
	email := getEnvOrDie("JIRA_EMAIL")
	token := getEnvOrDie("JIRA_TOKEN")

	client := newJiraClient(baseURL, email, token)
	s := buildServer(client)
	server.ServeStdio(s)
}
```

- [ ] **Step 5: Run test — verify it passes**

```bash
cd agents/jira && go test ./... -v
```

Expected: PASS.

- [ ] **Step 6: Build the agent binary**

```bash
cd agents/jira && go build -o ../../bin/devos-agent-jira .
```

Expected: binary created at `bin/devos-agent-jira`.

- [ ] **Step 7: Commit**

```bash
cd ../..
git add agents/jira/ bin/
git commit -m "feat(agent/jira): add Jira MCP agent with list_issues and initiative tools"
```

---

## Task 6: MCP Agent — GitHub

**Files:**
- Create: `agents/github/main.go`, `agents/github/client.go`, `agents/github/server.go`, `agents/github/server_test.go`

- [ ] **Step 1: Write failing test**

`agents/github/server_test.go`:
```go
package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubClient_ListPRs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.URL.Path, "/search/issues")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"items":[{"number":42,"title":"Add K8s monitor","state":"open","html_url":"https://github.com/org/repo/pull/42","updated_at":"2026-05-09T10:00:00Z"}]}`))
	}))
	defer srv.Close()

	c := newGitHubClient("token", srv.URL)
	prs, err := c.listMyPRs("24h")
	require.NoError(t, err)
	require.Len(t, prs, 1)
	assert.Equal(t, 42, prs[0].Number)
	assert.Equal(t, "Add K8s monitor", prs[0].Title)
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd agents/github && go test ./... -v
```

Expected: compile error.

- [ ] **Step 3: Implement GitHub client**

`agents/github/client.go`:
```go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type ghClient struct {
	token   string
	baseURL string
	http    *http.Client
}

type pullRequest struct {
	Number  int
	Title   string
	State   string
	URL     string
	Updated string
}

func newGitHubClient(token, baseURL string) *ghClient {
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	return &ghClient{token: token, baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *ghClient) listMyPRs(window string) ([]pullRequest, error) {
	since := windowToISO(window)
	q := url.QueryEscape(fmt.Sprintf("type:pr author:@me updated:>%s", since))
	endpoint := fmt.Sprintf("%s/search/issues?q=%s&sort=updated&order=desc&per_page=20", c.baseURL, q)

	req, _ := http.NewRequest(http.MethodGet, endpoint, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github search: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Items []struct {
			Number  int    `json:"number"`
			Title   string `json:"title"`
			State   string `json:"state"`
			HTMLURL string `json:"html_url"`
			Updated string `json:"updated_at"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("github decode: %w", err)
	}

	prs := make([]pullRequest, len(result.Items))
	for i, raw := range result.Items {
		prs[i] = pullRequest{Number: raw.Number, Title: raw.Title, State: raw.State, URL: raw.HTMLURL, Updated: raw.Updated}
	}
	return prs, nil
}

func windowToISO(window string) string {
	d := 24 * time.Hour
	if window == "7d" {
		d = 7 * 24 * time.Hour
	}
	return time.Now().Add(-d).Format("2006-01-02")
}
```

`agents/github/server.go`:
```go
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

	tool := mcp.NewTool("list_prs",
		mcp.WithDescription("List pull requests authored by the current user"),
		mcp.WithString("window", mcp.Required(), mcp.Description("Time window: '24h' or '7d'")),
	)
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		window, _ := req.Params.Arguments["window"].(string)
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
```

`agents/github/main.go`:
```go
package main

import "github.com/mark3labs/mcp-go/server"

func main() {
	token := getEnvOrDie("GITHUB_TOKEN")
	client := newGitHubClient(token, "")
	s := buildServer(client)
	server.ServeStdio(s)
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd agents/github && go test ./... -v
```

Expected: PASS.

- [ ] **Step 5: Build the agent binary**

```bash
cd agents/github && go build -o ../../bin/devos-agent-github .
```

- [ ] **Step 6: Commit**

```bash
cd ../..
git add agents/github/ bin/
git commit -m "feat(agent/github): add GitHub MCP agent with list_prs tool"
```

---

## Task 7: MCP Agent — Slack

**Files:**
- Create: `agents/slack/main.go`, `agents/slack/client.go`, `agents/slack/server.go`, `agents/slack/server_test.go`

- [ ] **Step 1: Write failing test**

`agents/slack/server_test.go`:
```go
package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlackClient_PostMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/chat.postMessage", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true,"ts":"1234567890.123456"}`))
	}))
	defer srv.Close()

	c := newSlackClient("xoxb-token", srv.URL)
	err := c.postMessage("#standup", "Hello standup!")
	require.NoError(t, err)
}

func TestSlackClient_PostMessage_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
	}))
	defer srv.Close()

	c := newSlackClient("xoxb-token", srv.URL)
	err := c.postMessage("#bad-channel", "test")
	assert.ErrorContains(t, err, "channel_not_found")
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd agents/slack && go test ./... -v
```

Expected: compile error.

- [ ] **Step 3: Implement Slack client**

`agents/slack/client.go`:
```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type slackClient struct {
	token   string
	baseURL string
	http    *http.Client
}

func newSlackClient(token, baseURL string) *slackClient {
	if baseURL == "" {
		baseURL = "https://slack.com"
	}
	return &slackClient{token: token, baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

func (c *slackClient) postMessage(channel, text string) error {
	body, _ := json.Marshal(map[string]string{"channel": channel, "text": text})
	req, _ := http.NewRequest(http.MethodPost, c.baseURL+"/api/chat.postMessage", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("slack post: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("slack decode: %w", err)
	}
	if !result.OK {
		return fmt.Errorf("slack API error: %s", result.Error)
	}
	return nil
}
```

`agents/slack/server.go`:
```go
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

	tool := mcp.NewTool("post_message",
		mcp.WithDescription("Post a message to a Slack channel"),
		mcp.WithString("channel", mcp.Required(), mcp.Description("Slack channel e.g. #standup")),
		mcp.WithString("text", mcp.Required(), mcp.Description("Message text (markdown supported)")),
	)
	s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		channel, _ := req.Params.Arguments["channel"].(string)
		text, _ := req.Params.Arguments["text"].(string)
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
```

`agents/slack/main.go`:
```go
package main

import "github.com/mark3labs/mcp-go/server"

func main() {
	token := getEnvOrDie("SLACK_TOKEN")
	client := newSlackClient(token, "")
	s := buildServer(client)
	server.ServeStdio(s)
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd agents/slack && go test ./... -v
```

Expected: PASS.

- [ ] **Step 5: Build the agent binary**

```bash
cd agents/slack && go build -o ../../bin/devos-agent-slack .
```

- [ ] **Step 6: Commit**

```bash
cd ../..
git add agents/slack/ bin/
git commit -m "feat(agent/slack): add Slack MCP agent with post_message tool"
```

---

## Task 8: Go Orchestrator — Credential Store

**Files:**
- Create: `backend/internal/credentials/store.go`, `backend/internal/credentials/store_test.go`

- [ ] **Step 1: Write failing test**

`backend/internal/credentials/store_test.go`:
```go
package credentials_test

import (
	"testing"

	"github.com/devos/orchestrator/internal/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_SetAndGet(t *testing.T) {
	s := credentials.NewEnvStore() // env-backed for tests
	s.Set("test-key", "test-value")
	val, err := s.Get("test-key")
	require.NoError(t, err)
	assert.Equal(t, "test-value", val)
}

func TestStore_Missing(t *testing.T) {
	s := credentials.NewEnvStore()
	_, err := s.Get("nonexistent-key")
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/credentials/... -v
```

Expected: compile error.

- [ ] **Step 3: Implement credential store**

`backend/internal/credentials/store.go`:
```go
package credentials

import (
	"fmt"
	"os"

	keyring "github.com/zalando/go-keyring"
)

const service = "devos"

// Store reads and writes credentials.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

// KeychainStore uses the OS keychain (production).
type KeychainStore struct{}

func NewKeychainStore() *KeychainStore { return &KeychainStore{} }

func (s *KeychainStore) Get(key string) (string, error) {
	val, err := keyring.Get(service, key)
	if err != nil {
		return "", fmt.Errorf("credential %q not found: %w", key, err)
	}
	return val, nil
}

func (s *KeychainStore) Set(key, value string) error {
	return keyring.Set(service, key, value)
}

// EnvStore uses in-memory map (for tests and dev without keychain).
type EnvStore struct {
	data map[string]string
}

func NewEnvStore() *EnvStore {
	data := map[string]string{}
	// Pre-populate from environment variables for local dev
	for _, k := range []string{"JIRA_BASE_URL", "JIRA_EMAIL", "JIRA_TOKEN", "GITHUB_TOKEN", "SLACK_TOKEN"} {
		if v := os.Getenv(k); v != "" {
			data[k] = v
		}
	}
	return &EnvStore{data: data}
}

func (s *EnvStore) Get(key string) (string, error) {
	v, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("credential %q not set", key)
	}
	return v, nil
}

func (s *EnvStore) Set(key, value string) error {
	s.data[key] = value
	return nil
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/credentials/... -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/credentials/
git commit -m "feat(backend): add credential store with keychain and env backends"
```

---

## Task 9: Go Orchestrator — Pipeline Runner + Daily Standup

**Files:**
- Create: `backend/internal/pipeline/runner.go`, `backend/internal/pipeline/standup.go`, `backend/internal/pipeline/pipeline_test.go`

- [ ] **Step 1: Write failing test**

`backend/internal/pipeline/pipeline_test.go`:
```go
package pipeline_test

import (
	"context"
	"strings"
	"testing"

	"github.com/devos/orchestrator/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAI returns a fixed response.
type mockAI struct{ response string }

func (m *mockAI) Generate(ctx context.Context, prompt string) (string, error) {
	return m.response, nil
}
func (m *mockAI) GenerateStream(ctx context.Context, prompt string) (<-chan string, error) {
	ch := make(chan string, 1)
	ch <- m.response
	close(ch)
	return ch, nil
}

// mockToolResult is a canned tool output.
type mockToolFn func(tool string, args map[string]any) (string, error)

func TestDailyStandup_BuildPrompt(t *testing.T) {
	jiraOutput := "- [PLAT-1] Fix auth (Status: Done)"
	ghOutput := "- PR #42: Add feature (merged)"

	prompt := pipeline.BuildDailyStandupPrompt(jiraOutput, ghOutput, pipeline.DefaultDailyTemplate)

	assert.Contains(t, prompt, jiraOutput)
	assert.Contains(t, prompt, ghOutput)
	assert.Contains(t, prompt, "Yesterday")
}

func TestDailyStandup_Run(t *testing.T) {
	ai := &mockAI{response: "**Yesterday:** Fixed auth\n**Today:** Build pipeline\n**Blockers:** None"}

	result, err := pipeline.RunDailyStandup(context.Background(), pipeline.DailyStandupInput{
		JiraOutput: "- [PLAT-1] Fix auth",
		GHOutput:   "- PR #42: merged",
		Template:   pipeline.DefaultDailyTemplate,
	}, ai)

	require.NoError(t, err)
	assert.True(t, strings.Contains(result, "Yesterday") || strings.Contains(result, "Fixed"))
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/pipeline/... -v
```

Expected: compile error.

- [ ] **Step 3: Implement pipeline runner and daily standup**

`backend/internal/pipeline/runner.go`:
```go
package pipeline

import (
	"context"
	"sync"
)

// ToolFn is a function that calls a single MCP tool and returns its text output.
type ToolFn func(ctx context.Context) (string, error)

// FanOut runs all fns concurrently and returns results in the same order.
// If any fn errors, its slot contains an empty string and the error is collected.
func FanOut(ctx context.Context, fns []ToolFn) ([]string, []error) {
	results := make([]string, len(fns))
	errs := make([]error, len(fns))
	var wg sync.WaitGroup
	for i, fn := range fns {
		wg.Add(1)
		go func(idx int, f ToolFn) {
			defer wg.Done()
			results[idx], errs[idx] = f(ctx)
		}(i, fn)
	}
	wg.Wait()
	return results, errs
}
```

`backend/internal/pipeline/standup.go`:
```go
package pipeline

import (
	"context"
	"fmt"

	"github.com/devos/orchestrator/internal/claude"
)

const DefaultDailyTemplate = `You are a DevOps engineer writing a brief daily standup.
Given the following Jira tickets and GitHub pull requests from the last 24 hours, write a standup update.

Jira activity:
%s

GitHub activity:
%s

Format your response EXACTLY as:
**Yesterday:** <what was completed or progressed — 2-4 bullet points>
**Today:** <what is planned — 2-4 bullet points>
**Blockers:** <any blockers, or "None">

Be concise. Use plain language.`

type DailyStandupInput struct {
	JiraOutput string
	GHOutput   string
	Template   string
}

func BuildDailyStandupPrompt(jiraOutput, ghOutput, template string) string {
	return fmt.Sprintf(template, jiraOutput, ghOutput)
}

// RunDailyStandup generates a standup summary using the AI provider.
func RunDailyStandup(ctx context.Context, input DailyStandupInput, ai claude.AIProvider) (string, error) {
	prompt := BuildDailyStandupPrompt(input.JiraOutput, input.GHOutput, input.Template)
	return ai.Generate(ctx, prompt)
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/pipeline/... -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/pipeline/
git commit -m "feat(backend): add pipeline runner and daily standup pipeline"
```

---

## Task 10: Go Orchestrator — Weekly Initiative Pipeline

**Files:**
- Modify: `backend/internal/pipeline/pipeline_test.go`
- Create: `backend/internal/pipeline/weekly.go`

- [ ] **Step 1: Write failing test**

Add to `backend/internal/pipeline/pipeline_test.go`:
```go
func TestWeekly_BuildPrompt(t *testing.T) {
	data := []pipeline.InitiativeSummary{
		{Name: "Auth Revamp", JiraOutput: "- [PLAT-10] Done", GHOutput: "- PR #1: merged"},
		{Name: "K8s Monitor", JiraOutput: "- [PLAT-20] In progress", GHOutput: ""},
	}
	prompt := pipeline.BuildWeeklyPrompt(data, pipeline.DefaultWeeklyTemplate)
	assert.Contains(t, prompt, "Auth Revamp")
	assert.Contains(t, prompt, "K8s Monitor")
	assert.Contains(t, prompt, "PLAT-10")
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/pipeline/... -v
```

Expected: compile error — `InitiativeSummary` not defined.

- [ ] **Step 3: Implement weekly pipeline**

`backend/internal/pipeline/weekly.go`:
```go
package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/devos/orchestrator/internal/claude"
)

const DefaultWeeklyTemplate = `You are a DevOps engineer writing a weekly initiative summary.
For each initiative below, write a progress update.

%s

For each initiative, format EXACTLY as:
## <Initiative Name>
**Progress:** <key work completed this week>
**Completed:** <tickets/PRs closed>
**Next week:** <planned work>
**Risks:** <risks or blockers, or "None">

Be concise and factual.`

// InitiativeSummary holds the raw data for one initiative.
type InitiativeSummary struct {
	Name       string
	JiraOutput string
	GHOutput   string
}

func BuildWeeklyPrompt(initiatives []InitiativeSummary, template string) string {
	var sb strings.Builder
	for _, init := range initiatives {
		sb.WriteString(fmt.Sprintf("=== Initiative: %s ===\n", init.Name))
		sb.WriteString("Jira activity:\n")
		if init.JiraOutput != "" {
			sb.WriteString(init.JiraOutput)
		} else {
			sb.WriteString("No Jira activity found.\n")
		}
		sb.WriteString("\nGitHub activity:\n")
		if init.GHOutput != "" {
			sb.WriteString(init.GHOutput)
		} else {
			sb.WriteString("No GitHub activity found.\n")
		}
		sb.WriteString("\n\n")
	}
	return fmt.Sprintf(template, sb.String())
}

// RunWeeklySummary generates a weekly summary for the given initiatives.
func RunWeeklySummary(ctx context.Context, initiatives []InitiativeSummary, template string, ai claude.AIProvider) (string, error) {
	prompt := BuildWeeklyPrompt(initiatives, template)
	return ai.Generate(ctx, prompt)
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/pipeline/... -v
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add backend/internal/pipeline/weekly.go
git commit -m "feat(backend): add weekly initiative summary pipeline"
```

---

## Task 11: Go Orchestrator — HTTP + WebSocket API Server

**Files:**
- Create: `backend/internal/api/server.go`, `backend/internal/api/server_test.go`

- [ ] **Step 1: Write failing test**

`backend/internal/api/server_test.go`:
```go
package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devos/orchestrator/internal/api"
	"github.com/stretchr/testify/assert"
)

func TestServer_HealthCheck(t *testing.T) {
	srv := api.NewServer("0")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	srv.Router().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
```

- [ ] **Step 2: Run test — verify it fails**

```bash
cd backend && go test ./internal/api/... -v
```

Expected: compile error.

- [ ] **Step 3: Implement API server**

`backend/internal/api/server.go`:
```go
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"sync"

	"github.com/devos/orchestrator/internal/claude"
	"github.com/devos/orchestrator/internal/credentials"
	"github.com/devos/orchestrator/internal/mcp"
	"github.com/devos/orchestrator/internal/pipeline"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

type Server struct {
	port   string
	router *chi.Mux
	creds  credentials.Store
	ai     claude.AIProvider
	mcpHost *mcp.Host
}

func NewServer(port string) *Server {
	creds := credentials.NewEnvStore()
	ai := claude.NewCLIProvider("")
	s := &Server{port: port, creds: creds, ai: ai, mcpHost: mcp.NewHost()}
	s.router = chi.NewRouter()
	s.routes()
	return s
}

func (s *Server) Router() http.Handler { return s.router }

func (s *Server) Start() error {
	return http.ListenAndServe(":"+s.port, s.router)
}

func (s *Server) routes() {
	s.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	s.router.Post("/api/pipeline/standup", s.handleDailyStandup)
	s.router.Post("/api/pipeline/weekly", s.handleWeeklySummary)
	s.router.Post("/api/pipeline/post", s.handlePostToSlack)
	s.router.Get("/ws", s.handleWebSocket)
}

// wsClients holds active WebSocket connections for broadcasting.
var (
	wsClients = map[*websocket.Conn]bool{}
	wsMu      sync.Mutex
)

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	wsMu.Lock()
	wsClients[conn] = true
	wsMu.Unlock()
	defer func() {
		wsMu.Lock()
		delete(wsClients, conn)
		wsMu.Unlock()
		conn.Close()
	}()
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func broadcast(msg map[string]string) {
	data, _ := json.Marshal(msg)
	wsMu.Lock()
	defer wsMu.Unlock()
	for conn := range wsClients {
		conn.WriteMessage(websocket.TextMessage, data)
	}
}

func (s *Server) handleDailyStandup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	jiraBin := agentBin("jira")
	ghBin := agentBin("github")

	results, _ := pipeline.FanOut(ctx, []pipeline.ToolFn{
		func(ctx context.Context) (string, error) {
			res, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin,
				AgentArgs:   s.agentEnv("jira"),
				Tool:        "list_issues",
				Args:        map[string]any{"window": "24h"},
			})
			if err != nil {
				return "", err
			}
			return res.Content, nil
		},
		func(ctx context.Context) (string, error) {
			res, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: ghBin,
				AgentArgs:   s.agentEnv("github"),
				Tool:        "list_prs",
				Args:        map[string]any{"window": "24h"},
			})
			if err != nil {
				return "", err
			}
			return res.Content, nil
		},
	})

	jiraOut := results[0]
	ghOut := results[1]

	ch, err := s.ai.GenerateStream(ctx, pipeline.BuildDailyStandupPrompt(jiraOut, ghOut, pipeline.DefaultDailyTemplate))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var full string
	for chunk := range ch {
		full += chunk
		broadcast(map[string]string{"type": "chunk", "text": chunk})
	}
	broadcast(map[string]string{"type": "done", "text": full})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": full})
}

type weeklyRequest struct {
	Initiatives []struct {
		Name string `json:"name"`
		Key  string `json:"key"`
	} `json:"initiatives"`
}

func (s *Server) handleWeeklySummary(w http.ResponseWriter, r *http.Request) {
	var req weeklyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	jiraBin := agentBin("jira")
	ghBin := agentBin("github")

	summaries := make([]pipeline.InitiativeSummary, len(req.Initiatives))
	var wg sync.WaitGroup
	for i, init := range req.Initiatives {
		wg.Add(1)
		go func(idx int, name, key string) {
			defer wg.Done()
			epicsRes, _ := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin, Tool: "list_initiative_epics",
				Args: map[string]any{"initiative_key": key},
			})
			issuesRes, _ := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin, Tool: "list_issues_for_epics",
				Args: map[string]any{"epic_keys": epicsRes.Content},
			})
			ghRes, _ := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: ghBin, Tool: "list_prs",
				Args: map[string]any{"window": "7d"},
			})
			summaries[idx] = pipeline.InitiativeSummary{
				Name:       name,
				JiraOutput: issuesRes.Content,
				GHOutput:   ghRes.Content,
			}
		}(i, init.Name, init.Key)
	}
	wg.Wait()

	ch, err := s.ai.GenerateStream(ctx, pipeline.BuildWeeklyPrompt(summaries, pipeline.DefaultWeeklyTemplate))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var full string
	for chunk := range ch {
		full += chunk
		broadcast(map[string]string{"type": "chunk", "text": chunk})
	}
	broadcast(map[string]string{"type": "done", "text": full})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": full})
}

type postRequest struct {
	Channel string `json:"channel"`
	Text    string `json:"text"`
}

func (s *Server) handlePostToSlack(w http.ResponseWriter, r *http.Request) {
	var req postRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	_, err := s.mcpHost.CallTool(r.Context(), mcp.ToolCallRequest{
		AgentBinary: agentBin("slack"),
		Tool:        "post_message",
		Args:        map[string]any{"channel": req.Channel, "text": req.Text},
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "posted"})
}

// agentBin returns the path to an agent binary.
// In dev: looks in ../bin/. In prod: same directory as orchestrator.
func agentBin(name string) string {
	candidates := []string{
		fmt.Sprintf("../bin/devos-agent-%s", name),
		fmt.Sprintf("./devos-agent-%s", name),
	}
	for _, c := range candidates {
		if _, err := exec.LookPath(c); err == nil {
			return c
		}
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return fmt.Sprintf("devos-agent-%s", name)
}

// agentEnv returns env vars to pass when spawning an agent.
func (s *Server) agentEnv(agent string) []string {
	// Agents read credentials from environment — we forward them.
	// In production, orchestrator reads from keychain and injects here.
	return nil // env vars are inherited from the orchestrator process for now
}
```


- [ ] **Step 4: Run test — verify it passes**

```bash
cd backend && go test ./internal/api/... -v
```

Expected: PASS (health check returns 200).

- [ ] **Step 5: Verify full backend compiles**

```bash
cd backend && go build ./...
```

Expected: no errors.

- [ ] **Step 6: Commit**

```bash
git add backend/internal/api/ backend/internal/pipeline/runner.go
git commit -m "feat(backend): add HTTP+WebSocket API server with standup and weekly endpoints"
```

---

## Task 12: React — WebSocket Client + API Helpers + Zustand Store

**Files:**
- Create: `src/lib/ws.ts`, `src/lib/api.ts`, `src/store/app.ts`

- [ ] **Step 1: Write failing test**

`src/store/app.test.ts`:
```ts
import { describe, it, expect, beforeEach } from "vitest"
import { useAppStore } from "./app"
import { act } from "@testing-library/react"

describe("useAppStore", () => {
  beforeEach(() => {
    useAppStore.setState({
      activePanel: "daily",
      standupOutput: "",
      weeklyOutput: "",
      isStreaming: false,
    })
  })

  it("sets active panel", () => {
    act(() => useAppStore.getState().setActivePanel("weekly"))
    expect(useAppStore.getState().activePanel).toBe("weekly")
  })

  it("appends streamed chunk", () => {
    act(() => useAppStore.getState().appendChunk("daily", "Hello "))
    act(() => useAppStore.getState().appendChunk("daily", "world"))
    expect(useAppStore.getState().standupOutput).toBe("Hello world")
  })

  it("sets streaming state", () => {
    act(() => useAppStore.getState().setStreaming(true))
    expect(useAppStore.getState().isStreaming).toBe(true)
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/store/app.test.ts
```

Expected: FAIL — cannot find module `./app`.

- [ ] **Step 3: Implement Zustand store**

`src/store/app.ts`:
```ts
import { create } from "zustand"

export type ActivePanel = "daily" | "weekly" | "settings"

interface AppState {
  activePanel: ActivePanel
  standupOutput: string
  weeklyOutput: string
  isStreaming: boolean
  setActivePanel: (panel: ActivePanel) => void
  appendChunk: (pipeline: "daily" | "weekly", chunk: string) => void
  setOutput: (pipeline: "daily" | "weekly", text: string) => void
  setStreaming: (v: boolean) => void
  resetOutput: (pipeline: "daily" | "weekly") => void
}

export const useAppStore = create<AppState>((set) => ({
  activePanel: "daily",
  standupOutput: "",
  weeklyOutput: "",
  isStreaming: false,
  setActivePanel: (panel) => set({ activePanel: panel }),
  appendChunk: (pipeline, chunk) =>
    set((s) => pipeline === "daily"
      ? { standupOutput: s.standupOutput + chunk }
      : { weeklyOutput: s.weeklyOutput + chunk }),
  setOutput: (pipeline, text) =>
    set(pipeline === "daily" ? { standupOutput: text } : { weeklyOutput: text }),
  setStreaming: (v) => set({ isStreaming: v }),
  resetOutput: (pipeline) =>
    set(pipeline === "daily" ? { standupOutput: "" } : { weeklyOutput: "" }),
}))
```

- [ ] **Step 4: Run test — verify it passes**

```bash
npm test -- src/store/app.test.ts
```

Expected: PASS.

- [ ] **Step 5: Implement WebSocket client**

`src/lib/ws.ts`:
```ts
import { useAppStore } from "../store/app"

const WS_URL = "ws://localhost:7474/ws"

let socket: WebSocket | null = null

export function connectWS() {
  if (socket && socket.readyState === WebSocket.OPEN) return
  socket = new WebSocket(WS_URL)
  socket.onmessage = (event) => {
    const msg = JSON.parse(event.data) as { type: string; text: string }
    const store = useAppStore.getState()
    const panel = store.activePanel === "weekly" ? "weekly" : "daily"
    if (msg.type === "chunk") {
      store.appendChunk(panel, msg.text)
    } else if (msg.type === "done") {
      store.setStreaming(false)
    }
  }
  socket.onclose = () => {
    setTimeout(connectWS, 2000) // reconnect
  }
}
```

`src/lib/api.ts`:
```ts
const BASE = "http://localhost:7474"

export async function runDailyStandup(): Promise<void> {
  useAppStore.getState().resetOutput("daily")
  useAppStore.getState().setStreaming(true)
  await fetch(`${BASE}/api/pipeline/standup`, { method: "POST" })
}

export async function runWeeklySummary(initiatives: { name: string; key: string }[]): Promise<void> {
  useAppStore.getState().resetOutput("weekly")
  useAppStore.getState().setStreaming(true)
  await fetch(`${BASE}/api/pipeline/weekly`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ initiatives }),
  })
}

export async function postToSlack(channel: string, text: string): Promise<void> {
  await fetch(`${BASE}/api/pipeline/post`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ channel, text }),
  })
}

// import fix
import { useAppStore } from "../store/app"
```

- [ ] **Step 6: Commit**

```bash
git add src/lib/ src/store/
git commit -m "feat(frontend): add Zustand store, WebSocket client, and API helpers"
```

---

## Task 13: React — Sidebar + App Shell

**Files:**
- Create: `src/components/Sidebar/Sidebar.tsx`, `src/components/Sidebar/Sidebar.test.tsx`
- Modify: `src/App.tsx`

- [ ] **Step 1: Write failing test**

`src/components/Sidebar/Sidebar.test.tsx`:
```tsx
import { describe, it, expect, vi } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { Sidebar } from "./Sidebar"

describe("Sidebar", () => {
  it("renders pipeline nav items", () => {
    render(<Sidebar activePanel="daily" onNavigate={vi.fn()} />)
    expect(screen.getByText("Daily Standup")).toBeInTheDocument()
    expect(screen.getByText("Weekly Summary")).toBeInTheDocument()
  })

  it("calls onNavigate when item clicked", () => {
    const nav = vi.fn()
    render(<Sidebar activePanel="daily" onNavigate={nav} />)
    fireEvent.click(screen.getByText("Weekly Summary"))
    expect(nav).toHaveBeenCalledWith("weekly")
  })

  it("highlights the active panel", () => {
    render(<Sidebar activePanel="weekly" onNavigate={vi.fn()} />)
    const weeklyItem = screen.getByText("Weekly Summary").closest("button")
    expect(weeklyItem).toHaveClass("bg-slate-800")
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/Sidebar/Sidebar.test.tsx
```

Expected: FAIL — cannot find module `./Sidebar`.

- [ ] **Step 3: Implement Sidebar**

`src/components/Sidebar/Sidebar.tsx`:
```tsx
import { ActivePanel } from "../../store/app"
import { ClipboardList, BarChart3, Settings } from "lucide-react"
import { cn } from "../../lib/utils"

interface Props {
  activePanel: ActivePanel
  onNavigate: (panel: ActivePanel) => void
}

const nav = [
  { id: "daily" as ActivePanel, label: "Daily Standup", icon: ClipboardList },
  { id: "weekly" as ActivePanel, label: "Weekly Summary", icon: BarChart3 },
]

export function Sidebar({ activePanel, onNavigate }: Props) {
  return (
    <aside className="w-48 flex flex-col bg-slate-950 border-r border-slate-800 py-3 px-2">
      <p className="px-2 mb-2 text-xs uppercase tracking-widest text-slate-500">Pipelines</p>
      {nav.map(({ id, label, icon: Icon }) => (
        <button
          key={id}
          onClick={() => onNavigate(id)}
          className={cn(
            "flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left w-full transition-colors",
            activePanel === id
              ? "bg-slate-800 text-slate-100"
              : "text-slate-400 hover:bg-slate-900 hover:text-slate-200"
          )}
        >
          <Icon size={15} />
          {label}
        </button>
      ))}
      <div className="flex-1" />
      <button
        onClick={() => onNavigate("settings")}
        className={cn(
          "flex items-center gap-2 px-3 py-2 rounded-md text-sm text-left w-full transition-colors",
          activePanel === "settings"
            ? "bg-slate-800 text-slate-100"
            : "text-slate-400 hover:bg-slate-900 hover:text-slate-200"
        )}
      >
        <Settings size={15} />
        Settings
      </button>
    </aside>
  )
}
```

- [ ] **Step 4: Update `src/App.tsx` to wire panels**

```tsx
import { useEffect } from "react"
import { useAppStore } from "./store/app"
import { Sidebar } from "./components/Sidebar/Sidebar"
import { DailyStandupPanel } from "./components/panels/DailyStandup/DailyStandupPanel"
import { WeeklySummaryPanel } from "./components/panels/WeeklySummary/WeeklySummaryPanel"
import { SettingsPanel } from "./components/Settings/SettingsPanel"
import { connectWS } from "./lib/ws"

export default function App() {
  const { activePanel, setActivePanel } = useAppStore()

  useEffect(() => { connectWS() }, [])

  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {activePanel === "daily" && <DailyStandupPanel />}
        {activePanel === "weekly" && <WeeklySummaryPanel />}
        {activePanel === "settings" && <SettingsPanel />}
      </main>
    </div>
  )
}
```

- [ ] **Step 5: Run test — verify it passes**

```bash
npm test -- src/components/Sidebar/Sidebar.test.tsx
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add src/components/Sidebar/ src/App.tsx
git commit -m "feat(frontend): add Sidebar navigation and App shell"
```

---

## Task 14: React — Daily Standup Panel

**Files:**
- Create: `src/components/panels/DailyStandup/DailyStandupPanel.tsx`, `src/components/panels/DailyStandup/DailyStandupPanel.test.tsx`

- [ ] **Step 1: Write failing test**

`src/components/panels/DailyStandup/DailyStandupPanel.test.tsx`:
```tsx
import { describe, it, expect, vi, beforeEach } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { DailyStandupPanel } from "./DailyStandupPanel"
import { useAppStore } from "../../../store/app"

vi.mock("../../../lib/api", () => ({
  runDailyStandup: vi.fn(),
  postToSlack: vi.fn(),
}))

describe("DailyStandupPanel", () => {
  beforeEach(() => {
    useAppStore.setState({ standupOutput: "", isStreaming: false })
  })

  it("renders Run button", () => {
    render(<DailyStandupPanel />)
    expect(screen.getByRole("button", { name: /run/i })).toBeInTheDocument()
  })

  it("shows output when store has content", () => {
    useAppStore.setState({ standupOutput: "**Yesterday:** Fixed auth" })
    render(<DailyStandupPanel />)
    expect(screen.getByText(/Fixed auth/)).toBeInTheDocument()
  })

  it("shows Post to Slack button when output is present", () => {
    useAppStore.setState({ standupOutput: "**Yesterday:** done" })
    render(<DailyStandupPanel />)
    expect(screen.getByRole("button", { name: /post to slack/i })).toBeInTheDocument()
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/panels/DailyStandup/DailyStandupPanel.test.tsx
```

Expected: FAIL — cannot find module.

- [ ] **Step 3: Implement DailyStandupPanel**

`src/components/panels/DailyStandup/DailyStandupPanel.tsx`:
```tsx
import { useState } from "react"
import { useAppStore } from "../../../store/app"
import { runDailyStandup, postToSlack } from "../../../lib/api"
import { Button } from "../../ui/button"
import { Textarea } from "../../ui/textarea"
import { Play, Send } from "lucide-react"

const DEFAULT_CHANNEL = "#standup"

export function DailyStandupPanel() {
  const { standupOutput, isStreaming, setOutput } = useAppStore()
  const [channel, setChannel] = useState(DEFAULT_CHANNEL)
  const [posting, setPosting] = useState(false)

  const handleRun = async () => {
    await runDailyStandup()
  }

  const handlePost = async () => {
    if (!standupOutput) return
    setPosting(true)
    try {
      await postToSlack(channel, standupOutput)
    } finally {
      setPosting(false)
    }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
        <div>
          <h1 className="text-base font-semibold">Daily Standup</h1>
          <p className="text-xs text-slate-500">Last 24 hours · Jira + GitHub → Claude</p>
        </div>
        <Button onClick={handleRun} disabled={isStreaming} size="sm">
          <Play size={14} className="mr-1" />
          {isStreaming ? "Running…" : "Run"}
        </Button>
      </div>

      <div className="flex-1 overflow-auto px-6 py-4">
        {standupOutput ? (
          <Textarea
            value={standupOutput}
            onChange={(e) => setOutput("daily", e.target.value)}
            className="min-h-48 bg-slate-900 border-slate-700 font-mono text-sm resize-none"
          />
        ) : (
          <div className="flex items-center justify-center h-32 text-slate-600 text-sm">
            {isStreaming ? "Generating…" : "Hit Run to generate today's standup"}
          </div>
        )}
      </div>

      {standupOutput && (
        <div className="flex items-center gap-3 px-6 py-3 border-t border-slate-800">
          <input
            value={channel}
            onChange={(e) => setChannel(e.target.value)}
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1 text-sm text-slate-300 w-40"
            placeholder="#channel"
          />
          <div className="flex-1" />
          <Button onClick={handlePost} disabled={posting} variant="default" size="sm">
            <Send size={14} className="mr-1" />
            {posting ? "Posting…" : "Post to Slack"}
          </Button>
        </div>
      )}
    </div>
  )
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
npm test -- src/components/panels/DailyStandup/DailyStandupPanel.test.tsx
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add src/components/panels/DailyStandup/
git commit -m "feat(frontend): add Daily Standup panel with run, edit, and post actions"
```

---

## Task 15: React — Weekly Summary Panel

**Files:**
- Create: `src/components/panels/WeeklySummary/WeeklySummaryPanel.tsx`, `src/components/panels/WeeklySummary/WeeklySummaryPanel.test.tsx`

- [ ] **Step 1: Write failing test**

`src/components/panels/WeeklySummary/WeeklySummaryPanel.test.tsx`:
```tsx
import { describe, it, expect, vi, beforeEach } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { WeeklySummaryPanel } from "./WeeklySummaryPanel"
import { useAppStore } from "../../../store/app"

vi.mock("../../../lib/api", () => ({
  runWeeklySummary: vi.fn(),
  postToSlack: vi.fn(),
}))

const mockInitiatives = [{ name: "Auth Revamp", key: "AUTH-INIT-1" }]

describe("WeeklySummaryPanel", () => {
  beforeEach(() => {
    useAppStore.setState({ weeklyOutput: "", isStreaming: false })
    localStorage.setItem("devos:initiatives", JSON.stringify(mockInitiatives))
  })

  it("renders initiative checkboxes from localStorage", () => {
    render(<WeeklySummaryPanel />)
    expect(screen.getByText("Auth Revamp")).toBeInTheDocument()
  })

  it("renders Run button", () => {
    render(<WeeklySummaryPanel />)
    expect(screen.getByRole("button", { name: /run/i })).toBeInTheDocument()
  })

  it("shows output when store has content", () => {
    useAppStore.setState({ weeklyOutput: "## Auth Revamp\n**Progress:** Done" })
    render(<WeeklySummaryPanel />)
    expect(screen.getByText(/Auth Revamp/)).toBeInTheDocument()
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/panels/WeeklySummary/WeeklySummaryPanel.test.tsx
```

Expected: FAIL.

- [ ] **Step 3: Implement WeeklySummaryPanel**

`src/components/panels/WeeklySummary/WeeklySummaryPanel.tsx`:
```tsx
import { useState } from "react"
import { useAppStore } from "../../../store/app"
import { runWeeklySummary, postToSlack } from "../../../lib/api"
import { Button } from "../../ui/button"
import { Textarea } from "../../ui/textarea"
import { Play, Send } from "lucide-react"

interface Initiative { name: string; key: string }

function loadInitiatives(): Initiative[] {
  try {
    return JSON.parse(localStorage.getItem("devos:initiatives") || "[]")
  } catch {
    return []
  }
}

const DEFAULT_CHANNEL = "#eng-weekly"

export function WeeklySummaryPanel() {
  const { weeklyOutput, isStreaming, setOutput } = useAppStore()
  const initiatives = loadInitiatives()
  const [selected, setSelected] = useState<Set<string>>(new Set(initiatives.map((i) => i.key)))
  const [channel, setChannel] = useState(DEFAULT_CHANNEL)
  const [posting, setPosting] = useState(false)

  const toggle = (key: string) =>
    setSelected((prev) => {
      const next = new Set(prev)
      next.has(key) ? next.delete(key) : next.add(key)
      return next
    })

  const handleRun = async () => {
    const chosen = initiatives.filter((i) => selected.has(i.key))
    await runWeeklySummary(chosen)
  }

  const handlePost = async () => {
    if (!weeklyOutput) return
    setPosting(true)
    try { await postToSlack(channel, weeklyOutput) } finally { setPosting(false) }
  }

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center justify-between px-6 py-4 border-b border-slate-800">
        <div>
          <h1 className="text-base font-semibold">Weekly Summary</h1>
          <p className="text-xs text-slate-500">Last 7 days · By initiative</p>
        </div>
        <Button onClick={handleRun} disabled={isStreaming || selected.size === 0} size="sm">
          <Play size={14} className="mr-1" />
          {isStreaming ? "Running…" : "Run"}
        </Button>
      </div>

      <div className="px-6 py-3 border-b border-slate-800 flex flex-wrap gap-3">
        {initiatives.length === 0 ? (
          <p className="text-xs text-slate-500">No initiatives configured — add them in Settings.</p>
        ) : (
          initiatives.map((i) => (
            <label key={i.key} className="flex items-center gap-2 text-sm text-slate-300 cursor-pointer">
              <input
                type="checkbox"
                checked={selected.has(i.key)}
                onChange={() => toggle(i.key)}
                className="accent-blue-500"
              />
              {i.name}
            </label>
          ))
        )}
      </div>

      <div className="flex-1 overflow-auto px-6 py-4">
        {weeklyOutput ? (
          <Textarea
            value={weeklyOutput}
            onChange={(e) => setOutput("weekly", e.target.value)}
            className="min-h-64 bg-slate-900 border-slate-700 font-mono text-sm resize-none"
          />
        ) : (
          <div className="flex items-center justify-center h-32 text-slate-600 text-sm">
            {isStreaming ? "Generating…" : "Select initiatives and hit Run"}
          </div>
        )}
      </div>

      {weeklyOutput && (
        <div className="flex items-center gap-3 px-6 py-3 border-t border-slate-800">
          <input
            value={channel}
            onChange={(e) => setChannel(e.target.value)}
            className="bg-slate-800 border border-slate-700 rounded px-3 py-1 text-sm text-slate-300 w-40"
            placeholder="#channel"
          />
          <div className="flex-1" />
          <Button onClick={handlePost} disabled={posting} size="sm">
            <Send size={14} className="mr-1" />
            {posting ? "Posting…" : "Post to Slack"}
          </Button>
        </div>
      )}
    </div>
  )
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
npm test -- src/components/panels/WeeklySummary/WeeklySummaryPanel.test.tsx
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add src/components/panels/WeeklySummary/
git commit -m "feat(frontend): add Weekly Summary panel with initiative selection"
```

---

## Task 16: React — Settings Panel

**Files:**
- Create: `src/components/Settings/SettingsPanel.tsx`, `src/components/Settings/SettingsPanel.test.tsx`

- [ ] **Step 1: Write failing test**

`src/components/Settings/SettingsPanel.test.tsx`:
```tsx
import { describe, it, expect } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { SettingsPanel } from "./SettingsPanel"

describe("SettingsPanel", () => {
  it("renders credential fields", () => {
    render(<SettingsPanel />)
    expect(screen.getByLabelText(/jira base url/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/jira email/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/jira token/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/github token/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/slack token/i)).toBeInTheDocument()
  })

  it("saves credentials to localStorage on Save", () => {
    render(<SettingsPanel />)
    fireEvent.change(screen.getByLabelText(/jira base url/i), { target: { value: "https://acme.atlassian.net" } })
    fireEvent.click(screen.getByRole("button", { name: /save/i }))
    const saved = JSON.parse(localStorage.getItem("devos:credentials") || "{}")
    expect(saved["JIRA_BASE_URL"]).toBe("https://acme.atlassian.net")
  })

  it("renders initiative management section", () => {
    render(<SettingsPanel />)
    expect(screen.getByText(/initiatives/i)).toBeInTheDocument()
    expect(screen.getByRole("button", { name: /add initiative/i })).toBeInTheDocument()
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/Settings/SettingsPanel.test.tsx
```

Expected: FAIL.

- [ ] **Step 3: Implement SettingsPanel**

`src/components/Settings/SettingsPanel.tsx`:
```tsx
import { useState } from "react"
import { Button } from "../ui/button"
import { Plus, Trash2 } from "lucide-react"

const CRED_KEYS = ["JIRA_BASE_URL", "JIRA_EMAIL", "JIRA_TOKEN", "GITHUB_TOKEN", "SLACK_TOKEN"] as const
const CRED_LABELS: Record<string, string> = {
  JIRA_BASE_URL: "Jira Base URL",
  JIRA_EMAIL: "Jira Email",
  JIRA_TOKEN: "Jira Token",
  GITHUB_TOKEN: "GitHub Token",
  SLACK_TOKEN: "Slack Token",
}

interface Initiative { name: string; key: string }

function loadCreds(): Record<string, string> {
  try { return JSON.parse(localStorage.getItem("devos:credentials") || "{}") } catch { return {} }
}
function loadInitiatives(): Initiative[] {
  try { return JSON.parse(localStorage.getItem("devos:initiatives") || "[]") } catch { return [] }
}

export function SettingsPanel() {
  const [creds, setCreds] = useState<Record<string, string>>(loadCreds)
  const [initiatives, setInitiatives] = useState<Initiative[]>(loadInitiatives)
  const [saved, setSaved] = useState(false)

  const handleSave = () => {
    localStorage.setItem("devos:credentials", JSON.stringify(creds))
    localStorage.setItem("devos:initiatives", JSON.stringify(initiatives))
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
  }

  const addInitiative = () =>
    setInitiatives((prev) => [...prev, { name: "", key: "" }])

  const updateInitiative = (idx: number, field: keyof Initiative, value: string) =>
    setInitiatives((prev) => prev.map((i, n) => n === idx ? { ...i, [field]: value } : i))

  const removeInitiative = (idx: number) =>
    setInitiatives((prev) => prev.filter((_, n) => n !== idx))

  return (
    <div className="overflow-auto h-full px-6 py-6 max-w-lg">
      <h1 className="text-base font-semibold mb-6">Settings</h1>

      <section className="mb-8">
        <h2 className="text-xs uppercase tracking-widest text-slate-500 mb-4">Credentials</h2>
        <div className="flex flex-col gap-4">
          {CRED_KEYS.map((key) => (
            <div key={key}>
              <label htmlFor={key} className="block text-sm text-slate-300 mb-1">
                {CRED_LABELS[key]}
              </label>
              <input
                id={key}
                type={key.includes("TOKEN") ? "password" : "text"}
                value={creds[key] ?? ""}
                onChange={(e) => setCreds((p) => ({ ...p, [key]: e.target.value }))}
                className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
                placeholder={key.includes("TOKEN") ? "••••••••" : ""}
              />
            </div>
          ))}
        </div>
      </section>

      <section className="mb-8">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-xs uppercase tracking-widest text-slate-500">Initiatives</h2>
          <Button onClick={addInitiative} size="sm" variant="outline">
            <Plus size={13} className="mr-1" /> Add Initiative
          </Button>
        </div>
        <div className="flex flex-col gap-3">
          {initiatives.map((init, idx) => (
            <div key={idx} className="flex gap-2 items-center">
              <input
                value={init.name}
                onChange={(e) => updateInitiative(idx, "name", e.target.value)}
                placeholder="Initiative name"
                className="flex-1 bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
              />
              <input
                value={init.key}
                onChange={(e) => updateInitiative(idx, "key", e.target.value)}
                placeholder="Jira key e.g. INIT-1"
                className="w-36 bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200"
              />
              <button onClick={() => removeInitiative(idx)} className="text-slate-500 hover:text-red-400">
                <Trash2 size={14} />
              </button>
            </div>
          ))}
        </div>
      </section>

      <Button onClick={handleSave}>{saved ? "Saved!" : "Save"}</Button>
    </div>
  )
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
npm test -- src/components/Settings/SettingsPanel.test.tsx
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add src/components/Settings/
git commit -m "feat(frontend): add Settings panel for credentials and initiatives"
```

---

## Task 16b: React — Command Palette (⌘K)

**Files:**
- Create: `src/components/CommandPalette/CommandPalette.tsx`, `src/components/CommandPalette/CommandPalette.test.tsx`
- Modify: `src/App.tsx`

- [ ] **Step 1: Write failing test**

`src/components/CommandPalette/CommandPalette.test.tsx`:
```tsx
import { describe, it, expect, vi } from "vitest"
import { render, screen, fireEvent } from "@testing-library/react"
import { CommandPalette } from "./CommandPalette"

describe("CommandPalette", () => {
  it("is hidden by default", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    expect(screen.queryByPlaceholderText(/search/i)).not.toBeInTheDocument()
  })

  it("opens on ⌘K keydown", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    fireEvent.keyDown(document, { key: "k", metaKey: true })
    expect(screen.getByPlaceholderText(/search/i)).toBeInTheDocument()
  })

  it("shows standup and weekly options", () => {
    render(<CommandPalette onNavigate={vi.fn()} onRun={vi.fn()} />)
    fireEvent.keyDown(document, { key: "k", metaKey: true })
    expect(screen.getByText(/daily standup/i)).toBeInTheDocument()
    expect(screen.getByText(/weekly summary/i)).toBeInTheDocument()
  })
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/CommandPalette/CommandPalette.test.tsx
```

Expected: FAIL.

- [ ] **Step 3: Implement CommandPalette**

`src/components/CommandPalette/CommandPalette.tsx`:
```tsx
import { useEffect, useState } from "react"
import { ActivePanel } from "../../store/app"

interface Command {
  id: string
  label: string
  action: "navigate" | "run"
  target: ActivePanel | "daily-run" | "weekly-run"
}

const COMMANDS: Command[] = [
  { id: "daily", label: "Daily Standup — open panel", action: "navigate", target: "daily" },
  { id: "weekly", label: "Weekly Summary — open panel", action: "navigate", target: "weekly" },
  { id: "settings", label: "Settings", action: "navigate", target: "settings" },
  { id: "daily-run", label: "Run Daily Standup now", action: "run", target: "daily-run" },
  { id: "weekly-run", label: "Run Weekly Summary now", action: "run", target: "weekly-run" },
]

interface Props {
  onNavigate: (panel: ActivePanel) => void
  onRun: (target: "daily-run" | "weekly-run") => void
}

export function CommandPalette({ onNavigate, onRun }: Props) {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState("")

  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "k") {
        e.preventDefault()
        setOpen((o) => !o)
        setQuery("")
      }
      if (e.key === "Escape") setOpen(false)
    }
    document.addEventListener("keydown", handler)
    return () => document.removeEventListener("keydown", handler)
  }, [])

  const filtered = COMMANDS.filter((c) => c.label.toLowerCase().includes(query.toLowerCase()))

  if (!open) return null

  const select = (cmd: Command) => {
    setOpen(false)
    if (cmd.action === "navigate") onNavigate(cmd.target as ActivePanel)
    else onRun(cmd.target as "daily-run" | "weekly-run")
  }

  return (
    <div className="fixed inset-0 z-50 flex items-start justify-center pt-24" onClick={() => setOpen(false)}>
      <div className="bg-slate-800 border border-slate-700 rounded-lg shadow-2xl w-full max-w-md" onClick={(e) => e.stopPropagation()}>
        <input
          autoFocus
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Search commands…"
          className="w-full bg-transparent px-4 py-3 text-sm text-slate-100 outline-none border-b border-slate-700"
        />
        <ul className="max-h-72 overflow-auto py-2">
          {filtered.map((cmd) => (
            <li key={cmd.id}>
              <button
                onClick={() => select(cmd)}
                className="w-full text-left px-4 py-2 text-sm text-slate-300 hover:bg-slate-700"
              >
                {cmd.label}
              </button>
            </li>
          ))}
          {filtered.length === 0 && (
            <li className="px-4 py-2 text-sm text-slate-500">No commands found</li>
          )}
        </ul>
      </div>
    </div>
  )
}
```

- [ ] **Step 4: Add CommandPalette to App.tsx**

Update `src/App.tsx` to include the palette:
```tsx
import { useEffect } from "react"
import { useAppStore } from "./store/app"
import { Sidebar } from "./components/Sidebar/Sidebar"
import { DailyStandupPanel } from "./components/panels/DailyStandup/DailyStandupPanel"
import { WeeklySummaryPanel } from "./components/panels/WeeklySummary/WeeklySummaryPanel"
import { SettingsPanel } from "./components/Settings/SettingsPanel"
import { CommandPalette } from "./components/CommandPalette/CommandPalette"
import { connectWS } from "./lib/ws"
import { runDailyStandup, runWeeklySummary } from "./lib/api"

export default function App() {
  const { activePanel, setActivePanel } = useAppStore()

  useEffect(() => { connectWS() }, [])

  const handleRun = (target: "daily-run" | "weekly-run") => {
    if (target === "daily-run") {
      setActivePanel("daily")
      runDailyStandup()
    } else {
      setActivePanel("weekly")
      // Weekly requires initiative selection — just navigate to panel
    }
  }

  return (
    <div className="flex h-screen bg-slate-950 text-slate-100">
      <CommandPalette onNavigate={setActivePanel} onRun={handleRun} />
      <Sidebar activePanel={activePanel} onNavigate={setActivePanel} />
      <main className="flex-1 overflow-hidden">
        {activePanel === "daily" && <DailyStandupPanel />}
        {activePanel === "weekly" && <WeeklySummaryPanel />}
        {activePanel === "settings" && <SettingsPanel />}
      </main>
    </div>
  )
}
```

- [ ] **Step 5: Run test — verify it passes**

```bash
npm test -- src/components/CommandPalette/CommandPalette.test.tsx
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add src/components/CommandPalette/ src/App.tsx
git commit -m "feat(frontend): add ⌘K command palette for pipeline navigation and triggers"
```

---

## Task 16c: React — Prompt Templates in Settings

**Files:**
- Modify: `src/components/Settings/SettingsPanel.tsx`

- [ ] **Step 1: Write failing test**

Add to `src/components/Settings/SettingsPanel.test.tsx`:
```tsx
it("renders prompt template fields", () => {
  render(<SettingsPanel />)
  expect(screen.getByLabelText(/daily standup template/i)).toBeInTheDocument()
  expect(screen.getByLabelText(/weekly summary template/i)).toBeInTheDocument()
})

it("saves custom prompt template", () => {
  render(<SettingsPanel />)
  const field = screen.getByLabelText(/daily standup template/i)
  fireEvent.change(field, { target: { value: "Custom prompt" } })
  fireEvent.click(screen.getByRole("button", { name: /save/i }))
  const saved = JSON.parse(localStorage.getItem("devos:templates") || "{}")
  expect(saved["daily"]).toBe("Custom prompt")
})
```

- [ ] **Step 2: Run test — verify it fails**

```bash
npm test -- src/components/Settings/SettingsPanel.test.tsx
```

Expected: FAIL on the new template assertions.

- [ ] **Step 3: Add template section to SettingsPanel**

Add after the initiatives section in `src/components/Settings/SettingsPanel.tsx`:

```tsx
// Add to state:
const [templates, setTemplates] = useState<Record<string, string>>(() => {
  try { return JSON.parse(localStorage.getItem("devos:templates") || "{}") } catch { return {} }
})

// Add to handleSave:
localStorage.setItem("devos:templates", JSON.stringify(templates))

// Add new section before the Save button:
<section className="mb-8">
  <h2 className="text-xs uppercase tracking-widest text-slate-500 mb-4">Prompt Templates</h2>
  <div className="flex flex-col gap-4">
    <div>
      <label htmlFor="tpl-daily" className="block text-sm text-slate-300 mb-1">
        Daily Standup Template
      </label>
      <textarea
        id="tpl-daily"
        rows={6}
        value={templates["daily"] ?? ""}
        onChange={(e) => setTemplates((p) => ({ ...p, daily: e.target.value }))}
        placeholder="Leave blank to use the built-in template"
        className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200 font-mono resize-y"
      />
    </div>
    <div>
      <label htmlFor="tpl-weekly" className="block text-sm text-slate-300 mb-1">
        Weekly Summary Template
      </label>
      <textarea
        id="tpl-weekly"
        rows={6}
        value={templates["weekly"] ?? ""}
        onChange={(e) => setTemplates((p) => ({ ...p, weekly: e.target.value }))}
        placeholder="Leave blank to use the built-in template"
        className="w-full bg-slate-800 border border-slate-700 rounded px-3 py-1.5 text-sm text-slate-200 font-mono resize-y"
      />
    </div>
  </div>
</section>
```

Also update `src/lib/api.ts` to pass saved templates to the API:
```ts
export async function runDailyStandup(): Promise<void> {
  useAppStore.getState().resetOutput("daily")
  useAppStore.getState().setStreaming(true)
  const templates = JSON.parse(localStorage.getItem("devos:templates") || "{}")
  await fetch(`${BASE}/api/pipeline/standup`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ template: templates["daily"] || "" }),
  })
}
```

Update `backend/internal/api/server.go` `handleDailyStandup` to accept optional template override:
```go
func (s *Server) handleDailyStandup(w http.ResponseWriter, r *http.Request) {
  var req struct{ Template string `json:"template"` }
  json.NewDecoder(r.Body).Decode(&req) // ignore error — template is optional
  template := pipeline.DefaultDailyTemplate
  if req.Template != "" {
    template = req.Template
  }
  // ... rest of handler using template variable
}
```

- [ ] **Step 4: Run test — verify it passes**

```bash
npm test -- src/components/Settings/SettingsPanel.test.tsx
```

Expected: all tests PASS including the new template ones.

- [ ] **Step 5: Commit**

```bash
git add src/components/Settings/ src/lib/api.ts backend/internal/api/server.go
git commit -m "feat: add user-editable prompt templates in Settings"
```

---

## Task 17: Tauri — Spawn Go Orchestrator at Startup

**Files:**
- Modify: `src-tauri/src/main.rs`, `src-tauri/tauri.conf.json`

- [ ] **Step 1: Add sidecar config to `tauri.conf.json`**

In `src-tauri/tauri.conf.json`, add the `externalBin` entry under `bundle`:
```json
{
  "bundle": {
    "externalBin": ["../bin/devos-orchestrator"]
  }
}
```

- [ ] **Step 2: Update `src-tauri/Cargo.toml` for sidecar support**

Ensure these features are enabled:
```toml
[dependencies]
tauri = { version = "2", features = ["shell-sidecar"] }
```

- [ ] **Step 3: Spawn orchestrator in `main.rs`**

`src-tauri/src/main.rs`:
```rust
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use tauri::Manager;

fn main() {
    tauri::Builder::default()
        .setup(|app| {
            let handle = app.handle().clone();

            // In dev: spawn the Go orchestrator directly from the built binary.
            // In prod: Tauri bundles it as an external binary.
            #[cfg(debug_assertions)]
            {
                use std::process::Command;
                std::thread::spawn(move || {
                    let status = Command::new("../backend/backend")
                        .env("DEVOS_PORT", "7474")
                        .status();
                    if let Err(e) = status {
                        eprintln!("Failed to start orchestrator: {e}");
                    }
                });
            }

            #[cfg(not(debug_assertions))]
            {
                let sidecar = handle.shell().sidecar("devos-orchestrator")
                    .expect("devos-orchestrator binary not found")
                    .env("DEVOS_PORT", "7474");
                let _ = sidecar.spawn();
            }

            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
```

- [ ] **Step 4: Build the orchestrator binary**

```bash
cd backend && go build -o ../backend/backend ./cmd/orchestrator/
```

- [ ] **Step 5: Run the app end-to-end**

```bash
npm run tauri dev
```

Expected:
- Tauri window opens
- Go orchestrator starts on port 7474
- `curl http://localhost:7474/health` returns `{"status":"ok"}`
- WebSocket connects (check browser console for no WS errors)

- [ ] **Step 6: Commit**

```bash
git add src-tauri/ backend/backend
git commit -m "feat(tauri): spawn Go orchestrator sidecar at startup"
```

---

## Task 18: End-to-End Smoke Test

**Goal:** Verify the full standup pipeline works with real credentials.

- [ ] **Step 1: Set up credentials in Settings**

Open the app → Settings → enter real values:
- Jira Base URL: `https://<org>.atlassian.net`
- Jira Email: your email
- Jira Token: your Jira API token
- GitHub Token: a GitHub PAT with `repo` scope
- Slack Token: a Slack Bot OAuth token (`xoxb-...`)

Click Save.

- [ ] **Step 2: Restart orchestrator with credentials**

The orchestrator currently reads credentials from env vars. Export them:
```bash
export JIRA_BASE_URL="https://<org>.atlassian.net"
export JIRA_EMAIL="you@example.com"
export JIRA_TOKEN="your-token"
export GITHUB_TOKEN="ghp_..."
export SLACK_TOKEN="xoxb-..."
```

Then restart the app: `npm run tauri dev`

- [ ] **Step 3: Run Daily Standup**

Click "Daily Standup" → click "Run".

Expected:
- Output panel streams text from Claude
- Content contains "Yesterday", "Today", "Blockers"

- [ ] **Step 4: Post to Slack**

Select `#standup` channel → click "Post to Slack".

Expected: Message appears in Slack channel.

- [ ] **Step 5: Configure an initiative and run Weekly Summary**

In Settings, add an initiative (name + Jira key). Save.

Click "Weekly Summary" → check the initiative → click "Run".

Expected: Summary grouped by initiative streams into the output panel.

- [ ] **Step 6: Commit smoke test notes**

```bash
git add .
git commit -m "chore: end-to-end smoke test passing — standup pipelines working"
```

---

## Post-MVP: Wire Credentials from Settings to Orchestrator

> The Settings panel saves credentials to `localStorage`. The Go orchestrator currently reads from env vars. The bridge — passing credentials from the UI to the orchestrator via Tauri commands — is a natural next task after the MVP smoke test passes.

**Approach:** Add a Tauri command `set_credential(key, value)` that calls `go-keyring` via a small Rust IPC handler, or pass them as env vars when restarting the orchestrator. Track as a follow-on task.

---

*Phase 2 (K8s Monitor, Logs Explorer) will be separate specs and plans.*
