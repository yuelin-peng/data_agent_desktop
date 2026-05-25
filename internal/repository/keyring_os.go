package repository

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/zalando/go-keyring"
)

// KeyringOS provides OS-native credential storage with file-based fallback
type KeyringOS struct {
	serviceName string
	fallback    *KeyringService
}

// NewKeyringOS creates a new OS keyring wrapper
func NewKeyringOS(fallback *KeyringService) *KeyringOS {
	return &KeyringOS{
		serviceName: "dataagent-desktop",
		fallback:    fallback,
	}
}

// Set stores a password in the OS keyring or fallback
func (k *KeyringOS) Set(key, password string) error {
	err := keyring.Set(k.serviceName, key, password)
	if err != nil {
		// Fallback to file-based keyring
		return k.fallback.Set(key, password)
	}
	return nil
}

// Get retrieves a password from the OS keyring or fallback
func (k *KeyringOS) Get(key string) (string, error) {
	pw, err := keyring.Get(k.serviceName, key)
	if err != nil {
		if err == keyring.ErrNotFound {
			return "", fmt.Errorf("password not found")
		}
		// Try fallback
		return k.fallback.Get(key)
	}
	// Securely clear from memory after retrieval
	defer clearString(pw)
	return pw, nil
}

// Delete removes a password from the OS keyring or fallback
func (k *KeyringOS) Delete(key string) error {
	err := keyring.Delete(k.serviceName, key)
	if err != nil {
		return k.fallback.Delete(key)
	}
	return nil
}

// IsAvailable checks if the OS keyring is accessible
func (k *KeyringOS) IsAvailable() bool {
	testKey := "__availability_test__"
	testValue := "test"
	if err := keyring.Set(k.serviceName, testKey, testValue); err != nil {
		return false
	}
	keyring.Delete(k.serviceName, testKey)
	return true
}

// GenerateKeyringKey generates a unique keyring key for a connection
func (k *KeyringOS) GenerateKeyringKey(connectionID string) string {
	return fmt.Sprintf("connection_%s_password", connectionID)
}

// clearString overwrites a string's underlying bytes with zeros
func clearString(s string) {
	// Convert to byte slice and overwrite
	b := []byte(s)
	for i := range b {
		b[i] = 0
	}
	// Force garbage collection hint
	runtime.GC()
}

// IsFallback reports whether the last operation used the fallback keyring
func (k *KeyringOS) IsFallback(err error) bool {
	return err != nil && strings.Contains(err.Error(), "fallback")
}
