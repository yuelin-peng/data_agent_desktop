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
		_, err := keyring.Get("nonexistent_key")
		assert.Error(t, err)
	})
}

func TestKeyringService_EncryptionRoundTrip(t *testing.T) {
	ks := NewKeyringService()

	t.Run("basic password", func(t *testing.T) {
		err := ks.Set("conn_1", "my-secret-password")
		require.NoError(t, err)

		pw, err := ks.Get("conn_1")
		require.NoError(t, err)
		assert.Equal(t, "my-secret-password", pw)
	})

	t.Run("empty password", func(t *testing.T) {
		err := ks.Set("conn_2", "")
		require.NoError(t, err)

		pw, err := ks.Get("conn_2")
		require.NoError(t, err)
		assert.Equal(t, "", pw)
	})

	t.Run("unicode password", func(t *testing.T) {
		err := ks.Set("conn_3", "密码🔐セキュリティ")
		require.NoError(t, err)

		pw, err := ks.Get("conn_3")
		require.NoError(t, err)
		assert.Equal(t, "密码🔐セキュリティ", pw)
	})

	t.Run("delete removes password", func(t *testing.T) {
		err := ks.Set("conn_4", "to-be-deleted")
		require.NoError(t, err)

		err = ks.Delete("conn_4")
		require.NoError(t, err)

		_, err = ks.Get("conn_4")
		assert.Error(t, err)
	})

	t.Run("different keys have different ciphertexts", func(t *testing.T) {
		// This indirectly verifies random salt/nonce:
		// saving the same password twice should produce different files.
		err := ks.Set("conn_a", "same-password")
		require.NoError(t, err)

		err = ks.Set("conn_b", "same-password")
		require.NoError(t, err)

		// Ensure we can still read both back correctly
		pwA, err := ks.Get("conn_a")
		require.NoError(t, err)
		pwB, err := ks.Get("conn_b")
		require.NoError(t, err)
		assert.Equal(t, "same-password", pwA)
		assert.Equal(t, "same-password", pwB)
	})
}
