# DevOS

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE) [![Contributing](https://img.shields.io/badge/contributions-welcome-brightgreen.svg)](CONTRIBUTING.md) [![Changelog](https://img.shields.io/badge/changelog-0.1.0-blue.svg)](CHANGELOG.md)

A macOS desktop app that auto-generates daily standups and weekly initiative summaries by pulling data from Jira, GitHub, and Slack, then synthesizing it with Claude AI.

## Stack

- **Desktop shell**: Tauri v2 (Rust)
- **Frontend**: React 19 + Vite + Zustand + Tailwind v4 + shadcn/ui
- **Backend**: Go orchestrator (HTTP + WebSocket on `:7474`)
- **Data agents**: Three independent Go MCP stdio servers (Jira, GitHub, Slack)
- **AI**: Claude CLI (`claude -p <prompt>`)

## Prerequisites

- [just](https://github.com/casey/just) — task runner (`brew install just`)
- Node.js + npm
- Go 1.22+
- Rust + cargo (for Tauri)
- [`claude` CLI](https://claude.ai/code) installed and authenticated

## Setup

### 1. Install dependencies

```bash
just install
```

### 2. Set credentials as environment variables

```bash
export GITHUB_TOKEN=ghp_...
export JIRA_BASE_URL=https://yourorg.atlassian.net
export JIRA_EMAIL=you@example.com
export JIRA_TOKEN=...
export SLACK_TOKEN=xoxb-...
```

## Running

```bash
just dev           # full desktop app — builds agents + orchestrator, then launches Tauri
just dev-frontend  # Vite only on :1420 (no Tauri shell)
just dev-backend   # Go orchestrator only on :7474 (agents must be built)
```

## Development

```bash
just test              # all tests (frontend + backend + agents)
just test-frontend     # Vitest
just test-backend      # Go orchestrator tests
just test-agents       # all three MCP agent test suites
just test-one <name>   # single Go test by name, e.g. just test-one TestFanOut
just build             # full production build → Tauri bundle
just clean             # remove all compiled artefacts
```

Run `just` with no arguments to list all available recipes.

## Configuration

Settings (credentials, Jira initiatives, prompt templates) are configured in the app's **Settings** panel and stored in `localStorage`. Credentials must also be available as environment variables for the Go orchestrator process to pick them up.

Prompt templates for standup and weekly summaries can be overridden in Settings. Leave blank to use the built-in defaults.

## IDE Setup

- [VS Code](https://code.visualstudio.com/) + [Tauri extension](https://marketplace.visualstudio.com/items?itemName=tauri-apps.tauri-vscode) + [rust-analyzer](https://marketplace.visualstudio.com/items?itemName=rust-lang.rust-analyzer)
