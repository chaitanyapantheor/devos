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

// mockToolFn type (unused directly but kept for future tests)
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
