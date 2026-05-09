package credentials

import (
	"fmt"
	"os"
	"sync"

	keyring "github.com/zalando/go-keyring"
)

const service = "devos"

// Store reads and writes credentials.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

var _ Store = (*KeychainStore)(nil)
var _ Store = (*EnvStore)(nil)

// KeychainStore uses the OS keychain (production).
type KeychainStore struct{}

func NewKeychainStore() *KeychainStore { return &KeychainStore{} }

func (s *KeychainStore) Get(key string) (string, error) {
	val, err := keyring.Get(service, key)
	if err != nil {
		return "", fmt.Errorf("credential %q not found: %w", key, err)
	}
	return val, nil
}

func (s *KeychainStore) Set(key, value string) error {
	if err := keyring.Set(service, key, value); err != nil {
		return fmt.Errorf("setting credential %q: %w", key, err)
	}
	return nil
}

// EnvStore uses in-memory map (for tests and dev without keychain).
type EnvStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewEnvStore() *EnvStore {
	data := map[string]string{}
	// Pre-populate from environment variables for local dev
	for _, k := range []string{"JIRA_BASE_URL", "JIRA_EMAIL", "JIRA_TOKEN", "GITHUB_TOKEN", "SLACK_TOKEN"} {
		if v := os.Getenv(k); v != "" {
			data[k] = v
		}
	}
	return &EnvStore{data: data}
}

func (s *EnvStore) Get(key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("credential %q not set", key)
	}
	return v, nil
}

func (s *EnvStore) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
	return nil
}
