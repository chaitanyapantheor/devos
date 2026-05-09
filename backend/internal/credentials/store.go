package credentials

import (
	"fmt"
	"os"

	keyring "github.com/zalando/go-keyring"
)

const service = "devos"

// Store reads and writes credentials.
type Store interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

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
	return keyring.Set(service, key, value)
}

// EnvStore uses in-memory map (for tests and dev without keychain).
type EnvStore struct {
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
	v, ok := s.data[key]
	if !ok {
		return "", fmt.Errorf("credential %q not set", key)
	}
	return v, nil
}

func (s *EnvStore) Set(key, value string) error {
	s.data[key] = value
	return nil
}
