package claude_test

import (
	"context"
	"strings"
	"testing"

	"github.com/devos/orchestrator/internal/claude"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCLIProvider_Generate(t *testing.T) {
	// Uses a fake binary that echoes its stdin prompt back
	p := claude.NewCLIProvider("echo")
	out, err := p.Generate(context.Background(), "hello world")
	require.NoError(t, err)
	assert.True(t, strings.Contains(out, "-p") || strings.Contains(out, "hello world"),
		"expected output to contain prompt text, got: %q", out)
}

func TestCLIProvider_GenerateStream(t *testing.T) {
	p := claude.NewCLIProvider("echo")
	ch, err := p.GenerateStream(context.Background(), "hello stream")
	require.NoError(t, err)
	var sb strings.Builder
	for chunk := range ch {
		sb.WriteString(chunk)
	}
	assert.NotEmpty(t, sb.String())
}
