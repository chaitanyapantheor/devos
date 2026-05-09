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
