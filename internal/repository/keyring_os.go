package repository

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

// KeyringOS provides OS-native credential storage with file-based fallback.
type KeyringOS struct {
	serviceName string
	fallback    Keyring
}

// NewKeyringOS creates a new OS keyring wrapper.
func NewKeyringOS(fallback Keyring) *KeyringOS {
	return &KeyringOS{
		serviceName: "dataagent-desktop",
		fallback:    fallback,
	}
}

// Set stores a password in the OS keyring or fallback.
func (k *KeyringOS) Set(key, password string) error {
	err := keyring.Set(k.serviceName, key, password)
	if err != nil {
		return k.fallback.Set(key, password)
	}
	return nil
}

// Get retrieves a password from the OS keyring or fallback.
func (k *KeyringOS) Get(key string) (string, error) {
	pw, err := keyring.Get(k.serviceName, key)
	if err != nil {
		if err == keyring.ErrNotFound {
			return "", fmt.Errorf("password not found")
		}
		return k.fallback.Get(key)
	}
	return pw, nil
}

// Delete removes a password from the OS keyring or fallback.
func (k *KeyringOS) Delete(key string) error {
	err := keyring.Delete(k.serviceName, key)
	if err != nil {
		return k.fallback.Delete(key)
	}
	return nil
}

// GenerateKeyringKey generates a unique keyring key for a connection.
func (k *KeyringOS) GenerateKeyringKey(connectionID string) string {
	return fmt.Sprintf("connection_%s_password", connectionID)
}

// IsAvailable checks if the OS keyring is accessible.
func (k *KeyringOS) IsAvailable() bool {
	testKey := "__availability_test__"
	testValue := "test"
	if err := keyring.Set(k.serviceName, testKey, testValue); err != nil {
		return false
	}
	_ = keyring.Delete(k.serviceName, testKey)
	return true
}
