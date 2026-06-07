package llm

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// mockKeyring implements KeyringGetter for testing
type mockKeyring struct {
	keys map[string]string
}

func (m *mockKeyring) Get(key string) (string, error) {
	if val, ok := m.keys[key]; ok {
		return val, nil
	}
	return "", fmt.Errorf("key not found")
}

func TestAuthValidator_MissingKeyringID(t *testing.T) {
	keyring := &mockKeyring{keys: map[string]string{}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate("https://api.example.com/v1", "", nil)

	if result.Valid {
		t.Fatal("Expected validation to fail for empty keyring ID")
	}
	if result.Error == nil {
		t.Fatal("Expected error for missing keyring ID")
	}
	if result.Error.Code != 4601 {
		t.Fatalf("Expected error code 4601, got %d", result.Error.Code)
	}
}

func TestAuthValidator_MissingAPIKey(t *testing.T) {
	keyring := &mockKeyring{keys: map[string]string{}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate("https://api.example.com/v1", "model_123_apikey", nil)

	if result.Valid {
		t.Fatal("Expected validation to fail for missing API key")
	}
	if result.Error == nil {
		t.Fatal("Expected error for missing API key")
	}
	if result.Error.Code != 4601 {
		t.Fatalf("Expected error code 4601, got %d", result.Error.Code)
	}
}

func TestAuthValidator_EmptyAPIKey(t *testing.T) {
	keyring := &mockKeyring{keys: map[string]string{"model_123_apikey": ""}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate("https://api.example.com/v1", "model_123_apikey", nil)

	if result.Valid {
		t.Fatal("Expected validation to fail for empty API key")
	}
	if result.Error == nil {
		t.Fatal("Expected error for empty API key")
	}
	if result.Error.Code != 4601 {
		t.Fatalf("Expected error code 4601, got %d", result.Error.Code)
	}
}

func TestAuthValidator_ValidKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer valid-key" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":[]}`))
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	keyring := &mockKeyring{keys: map[string]string{"model_123_apikey": "valid-key"}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate(server.URL, "model_123_apikey", nil)

	if !result.Valid {
		t.Fatalf("Expected validation to pass, got error: %v", result.Error)
	}
	if result.Error != nil {
		t.Fatalf("Expected no error, got: %v", result.Error)
	}
}

func TestAuthValidator_InvalidKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid key"}`))
	}))
	defer server.Close()

	keyring := &mockKeyring{keys: map[string]string{"model_123_apikey": "invalid-key"}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate(server.URL, "model_123_apikey", nil)

	if result.Valid {
		t.Fatal("Expected validation to fail for invalid key")
	}
	if result.Error == nil {
		t.Fatal("Expected error for invalid key")
	}
	if result.Error.Code != 4602 {
		t.Fatalf("Expected error code 4602, got %d", result.Error.Code)
	}
}

func TestAuthValidator_NetworkTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(10 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	keyring := &mockKeyring{keys: map[string]string{"model_123_apikey": "valid-key"}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate(server.URL, "model_123_apikey", nil)

	// Timeout should result in skipped ping, not an error
	if !result.Valid {
		t.Fatalf("Expected validation to pass on timeout (skipped), got error: %v", result.Error)
	}
	if !result.Skipped {
		t.Fatal("Expected Skipped to be true on network timeout")
	}
}

func TestAuthValidator_CustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom-Header") == "custom-value" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data":[]}`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	keyring := &mockKeyring{keys: map[string]string{"model_123_apikey": "valid-key"}}
	validator := NewAuthValidator(keyring)

	result := validator.Validate(server.URL, "model_123_apikey", map[string]string{"X-Custom-Header": "custom-value"})

	if !result.Valid {
		t.Fatalf("Expected validation to pass with custom headers, got error: %v", result.Error)
	}
}
