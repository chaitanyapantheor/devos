package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubClient_ListPRs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Contains(t, r.URL.Path, "/search/issues")
		assert.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"items":[{"number":42,"title":"Add K8s monitor","state":"open","html_url":"https://github.com/org/repo/pull/42","updated_at":"2026-05-09T10:00:00Z"}]}`))
	}))
	defer srv.Close()

	c := newGitHubClient("token", srv.URL)
	prs, err := c.listMyPRs("2026-05-01", "2026-05-09")
	require.NoError(t, err)
	require.Len(t, prs, 1)
	assert.Equal(t, 42, prs[0].Number)
	assert.Equal(t, "Add K8s monitor", prs[0].Title)
}
