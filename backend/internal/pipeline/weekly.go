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
