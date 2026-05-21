# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-05-21

### Added

- **Daily Standup panel** — triggers a standup generation run, streams AI output inline, supports editing and posting to Slack
- **Weekly Summary panel** — per-initiative summary driven by Jira epics and GitHub PRs over a configurable date range
- **Settings panel** — configure Jira, GitHub, and Slack credentials; manage Jira initiatives; override default AI prompt templates
- **Command palette** (`⌘K`) — keyboard navigation between panels and one-key pipeline triggers
- **Go orchestrator** — HTTP + WebSocket server on `:7474` with `/api/pipeline/standup`, `/api/pipeline/weekly`, and `/api/pipeline/post` endpoints; streams Claude output to all connected WebSocket clients
- **MCP agent binaries** — three independent stdio MCP servers: `devos-agent-github` (`list_prs`), `devos-agent-jira` (`list_issues`, `list_initiative_epics`, `list_issues_for_epics`), `devos-agent-slack` (`post_message`)
- **Tauri v2 desktop shell** — spawns the Go orchestrator at startup; window dimensions 1100×700 (min 900×500)
- **`since`/`until` date range parameters** on all agent tool calls, replacing the earlier `window` parameter
- **Credential store** with `EnvStore` (dev) and `KeychainStore` (prod via OS keychain)
- **Concurrent pipeline fan-out** (`pipeline.FanOut`) for parallel tool calls
- **WebSocket auto-reconnect** in the frontend (2 s backoff)
- **Stable UUID keys** for initiative list items in Settings

[Unreleased]: https://github.com/chaitanyapantheor/devos/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/chaitanyapantheor/devos/releases/tag/v0.1.0
