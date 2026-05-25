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

// KeyringService provides credential storage using local file encryption
type KeyringService struct {
	serviceName string
	dataDir     string
	mu          sync.RWMutex
	cache       map[string]string
}

// NewKeyringService creates a new keyring service
func NewKeyringService() *KeyringService {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".dataagent", "secrets")
	os.MkdirAll(dataDir, 0700)

	ks := &KeyringService{
		serviceName: "dataagent-desktop",
		dataDir:     dataDir,
		cache:       make(map[string]string),
	}
	ks.loadCache()
	return ks
}

// Set stores a password
func (k *KeyringService) Set(key, password string) error {
	k.mu.Lock()
	defer k.mu.Unlock()

	k.cache[key] = password
	return k.saveToFile(key, password)
}

// Get retrieves a password
func (k *KeyringService) Get(key string) (string, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	if pw, ok := k.cache[key]; ok {
		return pw, nil
	}

	// Try loading from file
	pw, err := k.loadFromFile(key)
	if err != nil {
		return "", fmt.Errorf("password not found")
	}
	k.cache[key] = pw
	return pw, nil
}

// Delete removes a password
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

// IsAvailable always returns true for file-based storage
func (k *KeyringService) IsAvailable() bool {
	return true
}

// GenerateKeyringKey generates a unique keyring key for a connection
func (k *KeyringService) GenerateKeyringKey(connectionID string) string {
	return fmt.Sprintf("connection_%s_password", connectionID)
}

func (k *KeyringService) loadCache() {
	// Load all existing passwords from files
	entries, _ := os.ReadDir(k.dataDir)
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".enc" {
			key := entry.Name()[:len(entry.Name())-4]
			if pw, err := k.loadFromFile(key); err == nil {
				k.cache[key] = pw
			}
		}
	}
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

// Simple AES encryption for credential storage
func encrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveKey(key))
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

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveKey(key))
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

func deriveKey(key []byte) []byte {
	// Use PBKDF2 with SHA-256 and 100,000 iterations for secure key derivation
	salt := sha256.Sum256(key)
	return pbkdf2.Key(key, salt[:], 100000, 32, sha256.New)
}
