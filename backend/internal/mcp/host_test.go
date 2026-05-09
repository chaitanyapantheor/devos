package mcp_test

import (
	"testing"

	mcphost "github.com/devos/orchestrator/internal/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHost_NewHost(t *testing.T) {
	h := mcphost.NewHost()
	assert.NotNil(t, h)
}

func TestHost_BuildRequest(t *testing.T) {
	req := mcphost.BuildCallToolRequest("my_tool", map[string]any{"param": "value"})
	require.NotNil(t, req)
	assert.Equal(t, "my_tool", req.Params.Name)
	assert.Equal(t, "value", req.Params.Arguments.(map[string]any)["param"])
}
