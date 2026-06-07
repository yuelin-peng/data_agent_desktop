package repository

import (
	"fmt"
	"sync"
)

// MockKeyring is an in-memory keyring for testing.
type MockKeyring struct {
	mu        sync.RWMutex
	data      map[string]string
	available bool
}

// NewMockKeyring creates a new mock keyring.
func NewMockKeyring() *MockKeyring {
	return &MockKeyring{
		data:      make(map[string]string),
		available: true,
	}
}

// Set stores a password.
func (m *MockKeyring) Set(key, password string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = password
	return nil
}

// Get retrieves a password.
func (m *MockKeyring) Get(key string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if pw, ok := m.data[key]; ok {
		return pw, nil
	}
	return "", fmt.Errorf("password not found")
}

// Delete removes a password.
func (m *MockKeyring) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

// IsAvailable returns the availability state.
func (m *MockKeyring) IsAvailable() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.available
}

// SetAvailable sets the availability state for testing.
func (m *MockKeyring) SetAvailable(available bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.available = available
}

// GenerateKeyringKey generates a key.
func (m *MockKeyring) GenerateKeyringKey(connectionID string) string {
	return "connection_" + connectionID + "_password"
}
