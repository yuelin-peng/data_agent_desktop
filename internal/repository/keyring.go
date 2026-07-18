package repository

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/pbkdf2"
)

// Keyring provides secure credential storage.
type Keyring interface {
	Set(key, password string) error
	Get(key string) (string, error)
	Delete(key string) error
	GenerateKeyringKey(connectionID string) string
}

// KeyringService provides credential storage using local file encryption
// with AES-256-GCM and PBKDF2 key derivation.
type KeyringService struct {
	serviceName string
	dataDir     string
	mu          sync.RWMutex
	cache       map[string]string
}

// NewKeyringService creates a new keyring service.
func NewKeyringService() *KeyringService {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "."
	}
	dataDir := filepath.Join(homeDir, ".dataagent", "secrets")
	_ = os.MkdirAll(dataDir, 0700)

	return &KeyringService{
		serviceName: "dataagent-desktop",
		dataDir:     dataDir,
		cache:       make(map[string]string),
	}
}

// Set stores a password.
func (k *KeyringService) Set(key, password string) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.cache[key] = password
	return k.saveToFile(key, password)
}

// Get retrieves a password.
func (k *KeyringService) Get(key string) (string, error) {
	k.mu.RLock()
	if pw, ok := k.cache[key]; ok {
		k.mu.RUnlock()
		return pw, nil
	}
	k.mu.RUnlock()

	pw, err := k.loadFromFile(key)
	if err != nil {
		return "", fmt.Errorf("password not found")
	}

	k.mu.Lock()
	k.cache[key] = pw
	k.mu.Unlock()
	return pw, nil
}

// Delete removes a password.
func (k *KeyringService) Delete(key string) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	delete(k.cache, key)
	filePath := filepath.Join(k.dataDir, key+".enc")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// GenerateKeyringKey generates a unique keyring key for a connection.
func (k *KeyringService) GenerateKeyringKey(connectionID string) string {
	return fmt.Sprintf("connection_%s_password", connectionID)
}

// IsAvailable always returns true for file-based storage.
func (k *KeyringService) IsAvailable() bool {
	return true
}

func (k *KeyringService) saveToFile(key, password string) error {
	filePath := filepath.Join(k.dataDir, key+".enc")
	encrypted, err := encrypt([]byte(password), []byte(k.serviceName))
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, encrypted, 0600)
}

func (k *KeyringService) loadFromFile(key string) (string, error) {
	filePath := filepath.Join(k.dataDir, key+".enc")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	decrypted, err := decrypt(data, []byte(k.serviceName))
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

// encrypt encrypts plaintext using AES-256-GCM with a random salt and nonce.
// Output format: [salt(16)][nonce(n)][ciphertext+tag].
func encrypt(plaintext, masterKey []byte) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	key := deriveKey(masterKey, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return append(salt, ciphertext...), nil
}

// decrypt decrypts ciphertext encrypted by encrypt.
func decrypt(ciphertext, masterKey []byte) ([]byte, error) {
	if len(ciphertext) < 16 {
		return nil, fmt.Errorf("ciphertext too short")
	}

	salt := ciphertext[:16]
	ciphertext = ciphertext[16:]

	key := deriveKey(masterKey, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// deriveKey uses PBKDF2 with SHA-256 and 100,000 iterations.
func deriveKey(masterKey, salt []byte) []byte {
	return pbkdf2.Key(masterKey, salt, 100000, 32, sha256.New)
}
