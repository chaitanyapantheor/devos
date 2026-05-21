package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/devos/orchestrator/internal/claude"
	"github.com/devos/orchestrator/internal/credentials"
	"github.com/devos/orchestrator/internal/mcp"
	"github.com/devos/orchestrator/internal/pipeline"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

type Server struct {
	port    string
	router  *chi.Mux
	creds   credentials.Store
	ai      claude.AIProvider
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

type standupRequest struct {
	StartDate string `json:"startDate"` // YYYY-MM-DD, defaults to yesterday
	EndDate   string `json:"endDate"`   // YYYY-MM-DD, defaults to today
}

func (s *Server) handleDailyStandup(w http.ResponseWriter, r *http.Request) {
	var req standupRequest
	if r.ContentLength > 0 {
		json.NewDecoder(r.Body).Decode(&req)
	}
	if req.StartDate == "" {
		req.StartDate = yesterdayStr()
	}
	if req.EndDate == "" {
		req.EndDate = todayStr()
	}

	ctx := r.Context()

	jiraBin := agentBin("jira")
	ghBin := agentBin("github")

	results, errs := pipeline.FanOut(ctx, []pipeline.ToolFn{
		func(ctx context.Context) (string, error) {
			res, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin,
				Tool:        "list_issues",
				Args:        map[string]any{"since": req.StartDate, "until": req.EndDate},
			})
			if err != nil {
				return "", err
			}
			return res.Content, nil
		},
		func(ctx context.Context) (string, error) {
			res, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: ghBin,
				Tool:        "list_prs",
				Args:        map[string]any{"since": req.StartDate, "until": req.EndDate},
			})
			if err != nil {
				return "", err
			}
			return res.Content, nil
		},
	})
	// Log any tool errors
	for i, err := range errs {
		if err != nil {
			fmt.Fprintf(os.Stderr, "standup fan-out[%d] error: %v\n", i, err)
		}
	}

	jiraOut := results[0]
	ghOut := results[1]

	ch, err := s.ai.GenerateStream(ctx, pipeline.BuildDailyStandupPrompt(jiraOut, ghOut, pipeline.DefaultDailyTemplate))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var sb strings.Builder
	for chunk := range ch {
		sb.WriteString(chunk)
		broadcast(map[string]string{"type": "chunk", "text": chunk})
	}
	full := sb.String()
	broadcast(map[string]string{"type": "done", "text": full})
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"result": full})
}

type weeklyRequest struct {
	Initiatives []struct {
		Name string `json:"name"`
		Key  string `json:"key"`
	} `json:"initiatives"`
	StartDate string `json:"startDate"` // YYYY-MM-DD, defaults to 7 days ago
	EndDate   string `json:"endDate"`   // YYYY-MM-DD, defaults to today
}

func (s *Server) handleWeeklySummary(w http.ResponseWriter, r *http.Request) {
	var req weeklyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if req.StartDate == "" {
		req.StartDate = daysAgoStr(7)
	}
	if req.EndDate == "" {
		req.EndDate = todayStr()
	}
	ctx := r.Context()
	jiraBin := agentBin("jira")
	ghBin := agentBin("github")

	errs := make([]error, len(req.Initiatives))
	summaries := make([]pipeline.InitiativeSummary, len(req.Initiatives))
	var wg sync.WaitGroup
	for i, init := range req.Initiatives {
		wg.Add(1)
		go func(idx int, name, key string) {
			defer wg.Done()
			epicsRes, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin, Tool: "list_initiative_epics",
				Args: map[string]any{"initiative_key": key},
			})
			if err != nil {
				errs[idx] = fmt.Errorf("epics for %s: %w", name, err)
				return
			}
			issuesRes, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: jiraBin, Tool: "list_issues_for_epics",
				Args: map[string]any{"epic_keys": epicsRes.Content},
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "issues for %s: %v\n", name, err)
				// continue with empty issues — partial data is better than nothing
			}
			ghRes, err := s.mcpHost.CallTool(ctx, mcp.ToolCallRequest{
				AgentBinary: ghBin, Tool: "list_prs",
				Args: map[string]any{"since": req.StartDate, "until": req.EndDate},
			})
			if err != nil {
				fmt.Fprintf(os.Stderr, "github PRs for %s: %v\n", name, err)
			}
			issuesContent := ""
			if issuesRes != nil {
				issuesContent = issuesRes.Content
			}
			ghContent := ""
			if ghRes != nil {
				ghContent = ghRes.Content
			}
			summaries[idx] = pipeline.InitiativeSummary{
				Name:       name,
				JiraOutput: issuesContent,
				GHOutput:   ghContent,
			}
		}(i, init.Name, init.Key)
	}
	wg.Wait()

	// Log any initiative-level errors (but proceed with partial data)
	for i, err := range errs {
		if err != nil {
			fmt.Fprintf(os.Stderr, "weekly initiative[%d] error: %v\n", i, err)
		}
	}

	ch, err := s.ai.GenerateStream(ctx, pipeline.BuildWeeklyPrompt(summaries, pipeline.DefaultWeeklyTemplate))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var sb strings.Builder
	for chunk := range ch {
		sb.WriteString(chunk)
		broadcast(map[string]string{"type": "chunk", "text": chunk})
	}
	full := sb.String()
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

func todayStr() string {
	return time.Now().Format("2006-01-02")
}

func yesterdayStr() string {
	return time.Now().AddDate(0, 0, -1).Format("2006-01-02")
}

func daysAgoStr(n int) string {
	return time.Now().AddDate(0, 0, -n).Format("2006-01-02")
}

// agentBin returns the path to an agent binary.
// Production (Tauri bundle): agents sit alongside the orchestrator in Contents/MacOS/,
// named with a target-triple suffix by Tauri — so we glob for "devos-agent-<name>*".
// Dev: falls back to bin/ relative to the working directory.
func agentBin(name string) string {
	if exe, err := os.Executable(); err == nil {
		pattern := filepath.Join(filepath.Dir(exe), fmt.Sprintf("devos-agent-%s*", name))
		if matches, _ := filepath.Glob(pattern); len(matches) > 0 {
			return matches[0]
		}
	}
	candidates := []string{
		fmt.Sprintf("../bin/devos-agent-%s", name),
		fmt.Sprintf("./devos-agent-%s", name),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
		if _, err := exec.LookPath(c); err == nil {
			return c
		}
	}
	return fmt.Sprintf("devos-agent-%s", name)
}
