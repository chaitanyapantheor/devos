# DevOS task runner — install just: https://github.com/casey/just

# List available recipes
default:
    @just --list

# ── Development ──────────────────────────────────────────────────────────────

# Start the full desktop app (Vite + Tauri + Go orchestrator)
dev: build-agents build-backend
    npm run tauri dev

# Start only the Vite frontend (no Tauri shell or orchestrator)
dev-frontend:
    npm run dev

# Start only the Go orchestrator (requires agent binaries already built)
dev-backend:
    cd backend && go run ./cmd/orchestrator

# ── Build ─────────────────────────────────────────────────────────────────────

# Build everything: agents → orchestrator → frontend → Tauri bundle
build: build-agents build-backend build-frontend
    npm run tauri build

# Build all three MCP agent binaries into bin/ and stamp target-triple copies for Tauri sidecar
build-agents:
    #!/usr/bin/env bash
    set -euo pipefail
    (cd agents/github && go build -o ../../bin/devos-agent-github .)
    (cd agents/jira   && go build -o ../../bin/devos-agent-jira .)
    (cd agents/slack  && go build -o ../../bin/devos-agent-slack .)
    triple=$(rustc -Vv | grep host | cut -d' ' -f2)
    cp bin/devos-agent-github "bin/devos-agent-github-${triple}"
    cp bin/devos-agent-jira   "bin/devos-agent-jira-${triple}"
    cp bin/devos-agent-slack  "bin/devos-agent-slack-${triple}"

# Build the Go orchestrator binary into bin/ and stamp a target-triple copy for Tauri sidecar
build-backend:
    #!/usr/bin/env bash
    set -euo pipefail
    (cd backend && go build -o ../bin/devos-orchestrator ./cmd/orchestrator)
    triple=$(rustc -Vv | grep host | cut -d' ' -f2)
    cp bin/devos-orchestrator "bin/devos-orchestrator-${triple}"

# Type-check and bundle the React frontend
build-frontend:
    npm run build

# ── Test ──────────────────────────────────────────────────────────────────────

# Run all tests (frontend + backend + agents)
test: test-frontend test-backend test-agents

# Run frontend Vitest tests
test-frontend:
    npm test -- --run

# Run Go orchestrator tests
test-backend:
    cd backend && go test ./...

# Run all MCP agent tests
test-agents:
    cd agents/github && go test ./...
    cd agents/jira   && go test ./...
    cd agents/slack  && go test ./...

# Run a single backend test by name, e.g.: just test-one TestFanOut
test-one name:
    cd backend && go test -run {{ name }} ./...

# ── Install ───────────────────────────────────────────────────────────────────

# Install all dependencies (npm + Go modules)
install: install-frontend install-go

# Install npm dependencies
install-frontend:
    npm install

# Download Go modules for backend and all agents
install-go:
    cd backend       && go mod download
    cd agents/github && go mod download
    cd agents/jira   && go mod download
    cd agents/slack  && go mod download

# ── Clean ─────────────────────────────────────────────────────────────────────

# Remove all build artefacts
clean:
    rm -f bin/devos-orchestrator bin/devos-orchestrator-*
    rm -f bin/devos-agent-github bin/devos-agent-github-*
    rm -f bin/devos-agent-jira   bin/devos-agent-jira-*
    rm -f bin/devos-agent-slack  bin/devos-agent-slack-*
    rm -f agents/jira/agent-jira
    rm -rf dist
    cd backend && go clean ./...
