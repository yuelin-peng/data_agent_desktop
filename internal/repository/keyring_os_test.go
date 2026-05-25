package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyringOS(t *testing.T) {
	fallback := NewKeyringService()
	keyring := NewKeyringOS(fallback)

	t.Run("Set and Get", func(t *testing.T) {
		err := keyring.Set("test_key", "test_password")
		require.NoError(t, err)

		pw, err := keyring.Get("test_key")
		require.NoError(t, err)
		assert.Equal(t, "test_password", pw)
	})

	t.Run("Delete", func(t *testing.T) {
		err := keyring.Set("delete_key", "delete_password")
		require.NoError(t, err)

		err = keyring.Delete("delete_key")
		require.NoError(t, err)

		_, err = keyring.Get("delete_key")
		assert.Error(t, err)
	})

	t.Run("GenerateKeyringKey", func(t *testing.T) {
		key := keyring.GenerateKeyringKey("conn_123")
		assert.Equal(t, "connection_conn_123_password", key)
	})

	t.Run("Fallback when not found", func(t *testing.T) {
		// Try to get a key that doesn't exist
		_, err := keyring.Get("nonexistent_key")
		assert.Error(t, err)
	})
}
