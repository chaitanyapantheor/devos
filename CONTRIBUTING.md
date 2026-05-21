# Contributing to DevOS

## Getting Started

1. Fork the repo and create a branch from `main`.
2. Follow the setup steps in [README.md](README.md) to get a working dev environment.
3. Make your changes, add tests where appropriate, and open a pull request.

## Project Structure

The repo contains four independent build targets — changes to one rarely require touching others:

| Directory | Language | What to change |
|-----------|----------|----------------|
| `src/` | TypeScript/React | Frontend UI, panels, state |
| `backend/` | Go | Orchestrator, pipelines, AI provider |
| `agents/github/` | Go | GitHub MCP agent |
| `agents/jira/` | Go | Jira MCP agent |
| `agents/slack/` | Go | Slack MCP agent |
| `src-tauri/` | Rust | Desktop shell, binary spawning |

## Making Changes

### Frontend (`src/`)

```bash
npm install
npm run dev          # hot-reload dev server on :1420
npm test             # run Vitest in watch mode
npm run build        # verify TypeScript compiles + Vite builds
```

### Go Orchestrator (`backend/`)

```bash
cd backend
go test ./...                                 # all tests
go test -run TestName ./internal/package/     # single test
go build -o orchestrator ./cmd/orchestrator   # rebuild binary
```

### MCP Agents (`agents/<name>/`)

Each agent is its own Go module. Build and test independently:

```bash
cd agents/jira
go test ./...
go build -o ../../bin/devos-agent-jira .
```

## Code Style

**TypeScript/React:**
- `.ts`/`.tsx` only — no `.js`/`.jsx`
- State changes go through Zustand (`src/store/app.ts`); components don't manage pipeline state locally
- UI primitives come from `src/components/ui/` (shadcn/ui wrappers)

**Go:**
- Run `gofmt` before committing
- New packages follow the existing pattern: interface defined first, then implementation(s)
- Credentials are always injected (via `credentials.Store`) — never read env vars directly in business logic

## Adding a New Agent

1. Create `agents/<name>/` with its own `go.mod` (`module github.com/devos/agent-<name>`)
2. Implement a `buildServer(client *<name>Client) *server.MCPServer` following the pattern in `agents/github/server.go`
3. Add a `main.go` that reads required env vars and starts the stdio MCP server
4. Build the binary to `bin/devos-agent-<name>`
5. Add calls from `backend/internal/api/server.go` using `agentBin("<name>")` + `s.mcpHost.CallTool(...)`

## Adding a New Pipeline

1. Add prompt template and `BuildXxxPrompt` helper in `backend/internal/pipeline/`
2. Add a handler in `backend/internal/api/server.go` following `handleDailyStandup` as a pattern — fan out tool calls, stream Claude output via `broadcast`
3. Add a corresponding `api.ts` function in the frontend that POSTs to the new endpoint
4. Add a panel component under `src/components/panels/`
5. Wire it into `App.tsx` and the `CommandPalette`

## Pull Requests

- Keep PRs focused — one logical change per PR
- Include a short description of what changed and why
- All existing tests must pass before review

## Releasing

1. **Bump versions** — update the version field in all three places to match:
   - `package.json`
   - `src-tauri/Cargo.toml`
   - `src-tauri/tauri.conf.json`

2. **Update `CHANGELOG.md`** — move items from `[Unreleased]` to a new versioned section, update the comparison links at the bottom.

3. **Commit and tag**:
   ```bash
   git commit -m "chore: release v<version>"
   git tag v<version>
   git push origin main --tags
   ```

   Pushing the tag triggers the [release workflow](.github/workflows/release.yml), which builds the Tauri app for both Apple Silicon and Intel, then creates a draft GitHub release with the installers attached.

4. **Publish the draft release** — review it on GitHub, paste the CHANGELOG section into the release notes, then publish.

## Reporting Bugs

Open a GitHub issue with:
- Steps to reproduce
- Expected vs actual behaviour
- Relevant logs from the orchestrator (stderr) or browser console
