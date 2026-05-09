package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJiraClient_ListIssues(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/rest/api/3/search", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"issues":[{"key":"PLAT-1","fields":{"summary":"Fix bug","status":{"name":"In Progress"},"updated":"2026-05-09T10:00:00.000Z"}}]}`))
	}))
	defer srv.Close()

	c := newJiraClient(srv.URL, "user@example.com", "token")
	issues, err := c.listIssuesSince("currentUser()", "2026-05-01", "2026-05-09")
	require.NoError(t, err)
	require.Len(t, issues, 1)
	assert.Equal(t, "PLAT-1", issues[0].Key)
	assert.Equal(t, "Fix bug", issues[0].Summary)
}
