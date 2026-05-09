package credentials_test

import (
	"testing"

	"github.com/devos/orchestrator/internal/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStore_SetAndGet(t *testing.T) {
	s := credentials.NewEnvStore() // env-backed for tests
	s.Set("test-key", "test-value")
	val, err := s.Get("test-key")
	require.NoError(t, err)
	assert.Equal(t, "test-value", val)
}

func TestStore_Missing(t *testing.T) {
	s := credentials.NewEnvStore()
	_, err := s.Get("nonexistent-key")
	assert.Error(t, err)
}
