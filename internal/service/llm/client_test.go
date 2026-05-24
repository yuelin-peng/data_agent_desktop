package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_SendChat(t *testing.T) {
	// Test with mock OpenAI-compatible server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("Expected path /chat/completions, got %s", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Fatalf("Expected POST method, got %s", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-key" {
			t.Fatalf("Expected Authorization header 'Bearer test-key', got '%s'", authHeader)
		}

		response := map[string]interface{}{
			"choices": []map[string]interface{}{
				{
					"message": map[string]interface{}{
						"role":    "assistant",
						"content": "Test response",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClient()
	messages := []ChatMessage{
		{Role: "user", Content: "Hello"},
	}

	resp, err := client.SendChat(server.URL, "test-model", "test-key", messages, 0.7, 2048, nil)
	if err != nil {
		t.Fatalf("Expected successful chat, got: %v", err)
	}

	if len(resp.Choices) == 0 {
		t.Fatal("Expected at least one choice in response")
	}

	if resp.Choices[0].Message.Content != "Test response" {
		t.Fatalf("Expected 'Test response', got '%s'", resp.Choices[0].Message.Content)
	}
}

func TestClient_TestEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"data": []}`))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := NewClient()

	err := client.TestEndpoint(server.URL, nil)
	if err != nil {
		t.Fatalf("Expected successful endpoint test, got: %v", err)
	}

	// Test unreachable endpoint
	err = client.TestEndpoint("http://localhost:99999", nil)
	if err == nil {
		t.Fatal("Expected error for unreachable endpoint")
	}
}

func TestClient_TestEndpointWithAuth(t *testing.T) {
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

	client := NewClient()

	// Test valid key
	err := client.TestEndpointWithAuth(server.URL, "valid-key", nil)
	if err != nil {
		t.Fatalf("Expected successful auth test, got: %v", err)
	}

	// Test invalid key
	err = client.TestEndpointWithAuth(server.URL, "invalid-key", nil)
	if err == nil {
		t.Fatal("Expected error for invalid key")
	}
}
