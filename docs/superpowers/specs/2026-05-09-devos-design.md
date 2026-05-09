# DevOS — Design Spec

**Date:** 2026-05-09  
**Status:** Approved  

---

## Overview

DevOS is an AI-native DevOps desktop app built for personal daily use. It automates repetitive DevOps workflows (standups, monitoring, log exploration) via orchestrated MCP agent pipelines driven by Claude. It is **not** a generic tool — it is a personalized console shaped around the user's specific workflows.

---

## Stack

| Layer | Choice |
|---|---|
| Desktop framework | Tauri (lightweight, native, no Electron overhead) |
| UI | React + TypeScript + Tailwind CSS + shadcn/ui |
| Backend runtime | Go (central orchestrator service) |
| AI | Claude CLI subprocess — coordinator brain (uses existing Claude Code auth) |
| Agent protocol | MCP (Model Context Protocol) |
| State | Zustand (React) |
| Credential storage | OS Keychain via Tauri `keyring` plugin |
| IPC | WebSocket + HTTP (localhost, Go ↔ React) |

---

## Architecture

### Three-Layer Model

```
┌─────────────────────────────────────────┐
│  Frontend (React + Tauri webview)       │
│  Sidebar · Panels · Command Palette ⌘K  │
└────────────┬────────────────────────────┘
             │ WebSocket / HTTP (localhost)
┌────────────▼────────────────────────────┐
│  Go Orchestrator (central service)      │
│  Claude API · MCP Host · Pipeline       │
│  Engine · Credential Store · Event Bus  │
└────────────┬────────────────────────────┘
             │ MCP Protocol (stdio / local socket)
┌────────────▼────────────────────────────┐
│  MCP Agent Servers (Go binaries)        │
│  Jira · GitHub · Slack · [K8s · Loki]  │
└─────────────────────────────────────────┘
```

### Go Orchestrator Responsibilities

- Spawns and manages MCP agent server processes
- Holds the Anthropic API client and calls Claude
- Runs pipeline logic (fan-out, aggregation, streaming)
- Reads credentials from OS Keychain at startup
- Exposes WebSocket for streaming and HTTP for actions to the React UI
- Claude API key and all tokens never touch the frontend

### MCP Agent Deployment

- **Development:** local sidecar Go processes, started independently for fast iteration
- **Distribution:** bundled as binaries inside the Tauri app, spawned by the Go orchestrator at startup

### AI Provider

The Go Orchestrator calls Claude by spawning the `claude` CLI as a subprocess — no API key required, uses the user's existing Claude Code authentication. The orchestrator writes the prompt to stdin and reads the response from stdout, streaming lines to the React UI via WebSocket as they arrive.

The Claude CLI invocation:
```
claude -p "<assembled prompt>" --output-format stream-json
```

Go wraps this behind an `AIProvider` interface so the implementation can be swapped (e.g., to direct Anthropic API, OpenAI, or Ollama) without changing pipeline logic.

**Requirement:** `claude` CLI must be installed and authenticated on the host machine.

---

## Phase 1 MVP — Standup Pipelines

### Scope

Two pipelines sharing the same Jira, GitHub, and Slack MCP agents:

1. **Daily Standup** — personal, last 24 hours
2. **Weekly Initiative Summary** — by configured initiatives, last 7 days

### MCP Agents (Phase 1)

| Agent | Tools |
|---|---|
| Jira | `list_issues`, `get_issue`, `list_epics`, `list_initiative_epics` |
| GitHub | `list_prs`, `get_pr` |
| Slack | `post_message`, `list_channels` |

---

## Pipeline: Daily Standup

**Trigger:** ⌘K → "standup" or sidebar click

**Flow:**
1. React sends `POST /api/pipeline/standup` to Go Orchestrator
2. Orchestrator fans out in parallel:
   - Jira MCP: `list_issues(assignee=me, updated_within=24h)`
   - GitHub MCP: `list_prs(author=me, state=open|merged, updated_within=24h)`
3. Results passed to Claude with the Daily Standup prompt template
4. Claude response streamed back via WebSocket — text appears word-by-word in the UI
5. User edits markdown in preview panel, selects Slack channel (default saved in Settings)
6. User clicks "Post to Slack" → `POST /api/pipeline/standup/post` → Slack MCP: `post_message`

**Prompt template (user-editable in Settings):**
```
Generate a concise standup update from the following Jira tickets and GitHub PRs.
Format:
**Yesterday:** <what was completed or progressed>
**Today:** <what is planned>
**Blockers:** <any blockers, or "None">
Keep it brief — 3-5 bullet points max.
```

---

## Pipeline: Weekly Initiative Summary

**Trigger:** ⌘K → "weekly" or sidebar click → checklist of saved initiatives

**Flow:**
1. React sends `POST /api/pipeline/weekly` with selected initiative IDs
2. Orchestrator traverses Jira hierarchy **per initiative in parallel:**
   - `list_initiative_epics(initiative_id)` → epic IDs
   - `list_issues(epic_ids, updated_within=7d)` → issues
   - GitHub MCP: `list_prs(updated_within=7d)` (filtered by branch/labels if available)
3. Results per initiative passed to Claude with Weekly Summary prompt template
4. Claude produces markdown grouped by initiative, streamed to UI
5. Preview panel shows **collapsible sections** — one per initiative
6. User edits, selects Slack channel, posts

**Prompt template (user-editable in Settings):**
```
Generate a weekly progress summary grouped by initiative.
For each initiative, include:
**Progress:** <key work completed this week>
**Completed:** <tickets/PRs closed>
**Next week:** <planned work>
**Risks:** <risks or blockers, or "None">
```

**Initiative configuration:** Saved list in Settings (initiative name + Jira initiative ID). Selected at trigger time via checkbox list — not free-form search.

---

## UI Layout

```
┌─────────────────────────────────────────────────┐
│  ● ● ●   DevOS                        ⌘K Search │
├──────────┬──────────────────────────────────────┤
│ Sidebar  │  Main Panel                          │
│          │                                      │
│ PIPELINES│  [Panel header: title + Run button]  │
│ ▶ Daily  │                                      │
│   Weekly │  [Streaming output — editable        │
│          │   markdown preview]                  │
│ MONITOR  │                                      │
│   K8s P2 │  [Channel picker] [Edit] [Post]      │
│   Logs P2│                                      │
│          │                                      │
│ ─────────│                                      │
│ ⚙ Settings                                      │
└──────────┴──────────────────────────────────────┘
```

- **Command Palette (⌘K):** global search across pipelines, actions, settings. Keyboard-first.
- **Streaming panel:** Claude output appears word-by-word via WebSocket.
- **Channel picker:** Slack channel saved per pipeline in Settings, overridable per post.
- **UI flexibility:** React component-based — layout, panels, and styling are easy to change without touching the backend.

---

## Credential Storage

All tokens stored in the OS Keychain via Tauri `keyring` plugin:

| Secret | Used by |
|---|---|
| Jira API token | Jira MCP agent |
| GitHub token | GitHub MCP agent |
| Slack OAuth token | Slack MCP agent |
| Kubeconfig | K8s MCP agent (Phase 2) |

Credentials are read by the Go Orchestrator at startup. If a required credential is missing, the app opens to the Settings screen with a setup prompt — it does not crash or block. Never stored in plain files or environment variables. Settings UI handles add/rotate flows.

---

## Phase 2 — Monitoring

- **K8s Monitor:** cluster overview, pod explorer, AI-assisted diagnosis ("why is this pod restarting?"). Uses `client-go` in the K8s MCP agent.
- **Logs Explorer:** Loki query builder + `gcloud logging` integration. AI-assisted filtering via natural language → query translation.

These are separate specs. Same orchestrator and MCP architecture applies.

---

## Project Structure

```
desktopApp/
├── src/                        # React frontend (Tauri webview)
│   ├── components/
│   │   ├── CommandPalette/
│   │   ├── Sidebar/
│   │   └── panels/
│   │       ├── DailyStandup/
│   │       └── WeeklySummary/
│   ├── store/                  # Zustand state
│   └── lib/                    # WebSocket client, API helpers
│
├── src-tauri/                  # Tauri (Rust) shell
│   └── src/
│
├── backend/                    # Go Orchestrator
│   ├── cmd/orchestrator/
│   ├── internal/
│   │   ├── mcp/                # MCP host: spawn + communicate with agents
│   │   ├── claude/             # Anthropic API client + streaming
│   │   ├── pipeline/           # Pipeline definitions and runner
│   │   ├── credentials/        # Keychain integration
│   │   └── api/                # HTTP + WebSocket server for React
│   └── go.mod
│
├── agents/                     # MCP agent servers (Go binaries)
│   ├── jira/
│   ├── github/
│   └── slack/
│
└── docs/
    └── superpowers/specs/
```

---

## Key Design Decisions

| Decision | Choice | Reason |
|---|---|---|
| Desktop framework | Tauri | Lightweight, native, no Electron RAM overhead |
| Orchestration | Go Orchestrator | Single entry point, Go handles concurrency, API keys stay server-side |
| Agent protocol | MCP | Standard protocol, agents are reusable outside this app |
| Agent deployment | Hybrid (sidecars dev, bundled prod) | Fast iteration in dev, self-contained distribution |
| AI provider | Claude CLI subprocess (abstracted behind interface) | No API key needed; uses existing Claude Code auth; interface allows future swap |
| Credentials | OS Keychain | Never plain-text, OS-native encryption |
| UI flexibility | React components | Easy to restyle/restructure without backend changes |
