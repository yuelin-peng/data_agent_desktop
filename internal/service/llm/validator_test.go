package llm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidator_ValidateEndpoint(t *testing.T) {
	client := NewClient()
	validator := NewValidator(client)

	// Test with mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data": []}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	err := validator.ValidateEndpoint(server.URL+"/v1", nil)
	if err != nil {
		t.Fatalf("Expected successful validation, got: %v", err)
	}

	// Test with empty URL
	err = validator.ValidateEndpoint("", nil)
	if err == nil {
		t.Fatal("Expected error for empty URL")
	}
}

func TestValidator_ValidateAPIKey(t *testing.T) {
	client := NewClient()
	validator := NewValidator(client)

	// Test with mock server that checks auth
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "Bearer valid-key" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data": []}`))
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer server.Close()

	// Test valid key
	err := validator.ValidateAPIKey(server.URL+"/v1", "valid-key", nil)
	if err != nil {
		t.Fatalf("Expected successful validation with valid key, got: %v", err)
	}

	// Test invalid key
	err = validator.ValidateAPIKey(server.URL+"/v1", "invalid-key", nil)
	if err == nil {
		t.Fatal("Expected error for invalid key")
	}

	// Test empty key
	err = validator.ValidateAPIKey(server.URL+"/v1", "", nil)
	if err == nil {
		t.Fatal("Expected error for empty key")
	}
}

func TestValidator_ValidateConfiguration(t *testing.T) {
	client := NewClient()
	validator := NewValidator(client)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data": []}`))
	}))
	defer server.Close()

	// Test free model (no auth required)
	err := validator.ValidateConfiguration(server.URL+"/v1", "", false, nil)
	if err != nil {
		t.Fatalf("Expected successful validation for free model, got: %v", err)
	}

	// Test paid model with valid key
	err = validator.ValidateConfiguration(server.URL+"/v1", "valid-key", true, nil)
	if err != nil {
		t.Fatalf("Expected successful validation for paid model, got: %v", err)
	}
}
