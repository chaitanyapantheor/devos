# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What This Is

**DevOS** is a macOS desktop app that auto-generates daily standups and weekly initiative summaries by pulling data from Jira, GitHub, and Slack, then synthesizing it with Claude AI. It is a Tauri v2 app (Rust shell + React frontend) backed by a Go orchestrator process.

## Architecture Overview

The app has four distinct layers that must all be running for end-to-end functionality:

```
Tauri (Rust)  ──spawns──►  Go Orchestrator  ──spawns──►  MCP Agent binaries
     │                           │                          (jira, github, slack)
     │                           │
     └── WebView (React) ◄───── HTTP + WebSocket (:7474)
```

### 1. Tauri Shell (`src-tauri/`)
Thin Rust wrapper. On startup (`src-tauri/src/lib.rs`) it spawns the Go orchestrator binary as a background process at `DEVOS_PORT=7474`. In dev it looks for `../../backend/orchestrator`; in prod it looks for `devos-orchestrator` alongside the app bundle.

### 2. Go Orchestrator (`backend/`)
The main backend. Exposes an HTTP+WebSocket server on `:7474`.

- **`internal/api/server.go`** — chi router with three pipeline endpoints and one WebSocket endpoint
- **`internal/pipeline/`** — `standup.go` and `weekly.go` contain prompt templates and `BuildXxxPrompt` helpers; `runner.go` provides `FanOut` for concurrent tool calls
- **`internal/mcp/host.go`** — spawns an agent binary per call via `mcpclient.NewStdioMCPClient` (stdio-based MCP protocol)
- **`internal/claude/provider.go`** — `CLIProvider` shells out to the `claude` CLI (`claude -p <prompt>`) and streams stdout byte-by-byte
- **`internal/credentials/store.go`** — `EnvStore` (dev: reads from env vars) and `KeychainStore` (prod: OS keychain via `go-keyring`)

### 3. MCP Agent Binaries (`agents/`)
Three independent Go modules, each a self-contained MCP stdio server:

| Agent | Binary | MCP Tools |
|-------|--------|-----------|
| `agents/github/` | `bin/devos-agent-github` | `list_prs` |
| `agents/jira/` | `bin/devos-agent-jira` | `list_issues`, `list_initiative_epics`, `list_issues_for_epics` |
| `agents/slack/` | `bin/devos-agent-slack` | `post_message` |

Each agent reads credentials from env vars (`GITHUB_TOKEN`, `JIRA_BASE_URL`/`JIRA_EMAIL`/`JIRA_TOKEN`, `SLACK_TOKEN`). The orchestrator resolves agent binaries from `../bin/devos-agent-<name>` in dev.

### 4. React Frontend (`src/`)
Vite + React 19 + Zustand + Tailwind v4 + shadcn/ui. State lives in `src/store/app.ts`. Communication with the backend uses:
- **REST** (`src/lib/api.ts`): POST to trigger pipelines
- **WebSocket** (`src/lib/ws.ts`): receives streamed `{type:"chunk", text}` and `{type:"done"}` messages; auto-reconnects every 2s

**Panels:**
- `DailyStandupPanel` — triggers standup, displays streaming markdown
- `WeeklySummaryPanel` — reads initiatives from localStorage, triggers weekly summary
- `SettingsPanel` — stores credentials, Jira initiatives, and prompt template overrides in `localStorage` under keys `devos:credentials`, `devos:initiatives`, `devos:templates`

**CommandPalette** (`cmd+k`) provides keyboard navigation between panels and triggers runs.

## Development Commands

A `Justfile` is provided at the repo root. Run `just` with no arguments to list all recipes. Key ones:

```bash
just install           # npm install + go mod download for all modules
just dev               # build agents + orchestrator, then launch full Tauri app
just dev-frontend      # Vite only on :1420
just dev-backend       # Go orchestrator only on :7474
just build             # full production build → Tauri .app bundle
just build-agents      # compile all three MCP agent binaries into bin/
just build-backend     # compile the Go orchestrator binary
just test              # all tests (frontend + backend + agents)
just test-one <name>   # single Go test, e.g. just test-one TestFanOut
just clean             # remove all compiled artefacts
```

Raw commands if `just` is not available:

```bash
# Frontend
npm run dev / npm run build / npm test -- --run

# Orchestrator
cd backend && go build -o orchestrator ./cmd/orchestrator
cd backend && go test ./internal/api/... 
cd backend && go test -run TestFanOut ./internal/pipeline/

# Agents
cd agents/github && go build -o ../../bin/devos-agent-github .
cd agents/jira   && go build -o ../../bin/devos-agent-jira .
cd agents/slack  && go build -o ../../bin/devos-agent-slack .
```

## Key Design Decisions

- **Per-call agent spawning**: `mcp/host.go` spawns a fresh agent process for every tool call (no persistent agent processes). This simplifies state management but adds subprocess overhead.
- **Streaming via WebSocket**: The HTTP pipeline endpoints trigger work and broadcast chunks to all WebSocket clients; the frontend WebSocket connection receives all pipeline output regardless of which panel triggered it — routing is done client-side via `activePanel` at the moment the chunk arrives.
- **Claude via CLI**: The `CLIProvider` shells out to the `claude` binary rather than using the API SDK. Requires `claude` to be installed and authenticated on the host.
- **Credentials in localStorage**: Settings panel saves credentials to `localStorage`, not the OS keychain. The orchestrator reads them from env vars (EnvStore). These two are not yet wired together — credentials must be set as env vars for the orchestrator to use them.
- **Path resolution**: Agent binaries and the orchestrator binary are resolved by checking hardcoded relative paths. In dev the paths assume CWD is `src-tauri/` (for `lib.rs`) or `backend/` (for `api/server.go`).

## Testing

Frontend tests use Vitest + jsdom + `@testing-library/react`. Each component has a collocated `.test.tsx` file. Reset Zustand state in `beforeEach` using `useAppStore.setState({...})`.

Backend tests use `testify`. The `api` package tests use `httptest.NewRecorder`. MCP agent tests use `httptest` or direct function calls — agents accept injected client interfaces.

No end-to-end or integration test suite exists yet.
