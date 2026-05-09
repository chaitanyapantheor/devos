package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/devos/orchestrator/internal/api"
	"github.com/stretchr/testify/assert"
)

func TestServer_HealthCheck(t *testing.T) {
	srv := api.NewServer("0")
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	srv.Router().ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
