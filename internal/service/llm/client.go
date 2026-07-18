package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Client provides a universal OpenAI-compatible LLM client
type Client struct {
	httpClient *http.Client
	sessionID  string
	classifier ErrorClassifier
}

// ChatMessage represents a message in the OpenAI chat format
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest represents an OpenAI-compatible chat completion request
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

// ChatResponse represents an OpenAI-compatible chat completion response
type ChatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

// NewClient creates a new universal LLM client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		sessionID:  "ses_" + uuid.New().String(),
		classifier: NewErrorClassifier(),
	}
}

// setOpencodeHeaders adds standard OpenCode headers to every request
func (c *Client) setOpencodeHeaders(req *http.Request) {
	req.Header.Set("x-opencode-client", "cli")
	req.Header.Set("x-opencode-project", "global")
	req.Header.Set("x-opencode-request", "msg_"+uuid.New().String())
	req.Header.Set("x-opencode-session", c.sessionID)
	req.Header.Set("User-Agent", "opencode/1.15.5 ai-sdk/provider-utils/4.0.23 runtime/bun/1.3.14")
}

// logRequest prints the HTTP request details including headers and body
func (c *Client) logRequest(req *http.Request) {
	var sb strings.Builder
	sb.WriteString("\n=== LLM Request ===\n")
	sb.WriteString(fmt.Sprintf("%s %s\n", req.Method, req.URL.String()))
	sb.WriteString("Headers:\n")
	for name, values := range req.Header {
		for _, value := range values {
			if strings.EqualFold(name, "Authorization") {
				sb.WriteString(fmt.Sprintf("  %s: Bearer ***\n", name))
			} else {
				sb.WriteString(fmt.Sprintf("  %s: %s\n", name, value))
			}
		}
	}
	if req.Body != nil {
		bodyBytes, _ := io.ReadAll(req.Body)
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		if len(bodyBytes) > 0 {
			var prettyJSON bytes.Buffer
			if err := json.Indent(&prettyJSON, bodyBytes, "", "  "); err == nil {
				sb.WriteString("Body:\n")
				sb.WriteString(prettyJSON.String())
				sb.WriteString("\n")
			} else {
				sb.WriteString(fmt.Sprintf("Body: %s\n", string(bodyBytes)))
			}
		}
	}
	sb.WriteString("===================\n")
	log.Print(sb.String())
}

// SendChat sends a chat completion request to the specified endpoint
func (c *Client) SendChat(baseURL, modelIdentifier, apiKey string, messages []ChatMessage, temperature float64, maxTokens int, headers map[string]string) (*ChatResponse, error) {
	reqBody := ChatRequest{
		Model:       modelIdentifier,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := baseURL + "/chat/completions"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	c.setOpencodeHeaders(req)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.logRequest(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		classification := c.classifier.Classify(resp.StatusCode, string(body))
		switch classification {
		case MissingCredentials:
			return nil, NewLLMAuthError(4601, ErrMissingAPIKey.Message, fmt.Sprintf("Provider returned %d: %s", resp.StatusCode, string(body)), MissingCredentials)
		case InvalidCredentials:
			return nil, NewLLMAuthError(4602, ErrInvalidAPIKey.Message, fmt.Sprintf("Provider returned %d: %s", resp.StatusCode, string(body)), InvalidCredentials)
		case RateLimited:
			return nil, NewLLMAuthError(4603, ErrRateLimited.Message, fmt.Sprintf("Provider returned %d: %s", resp.StatusCode, string(body)), RateLimited)
		case ProviderError:
			return nil, NewLLMAuthError(4604, ErrProviderError.Message, fmt.Sprintf("Provider returned %d: %s", resp.StatusCode, string(body)), ProviderError)
		default:
			return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
		}
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if chatResp.Error != nil {
		classification := c.classifier.Classify(0, chatResp.Error.Message)
		switch classification {
		case MissingCredentials:
			return nil, NewLLMAuthError(4601, ErrMissingAPIKey.Message, chatResp.Error.Message, MissingCredentials)
		case InvalidCredentials:
			return nil, NewLLMAuthError(4602, ErrInvalidAPIKey.Message, chatResp.Error.Message, InvalidCredentials)
		case RateLimited:
			return nil, NewLLMAuthError(4603, ErrRateLimited.Message, chatResp.Error.Message, RateLimited)
		case ProviderError:
			return nil, NewLLMAuthError(4604, ErrProviderError.Message, chatResp.Error.Message, ProviderError)
		default:
			return nil, fmt.Errorf("API error: %s", chatResp.Error.Message)
		}
	}

	return &chatResp, nil
}

// TestEndpoint validates that a base URL supports the OpenAI-compatible API format
func (c *Client) TestEndpoint(baseURL string, headers map[string]string) error {
	// Try a simple GET to the base URL or models endpoint
	url := baseURL + "/models"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}
	c.setOpencodeHeaders(req)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.logRequest(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("endpoint unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("endpoint returned status %d", resp.StatusCode)
	}

	return nil
}

// TestEndpointWithAuth validates a base URL with an API key
func (c *Client) TestEndpointWithAuth(baseURL, apiKey string, headers map[string]string) error {
	url := baseURL + "/models"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("invalid base URL: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+apiKey)
	c.setOpencodeHeaders(req)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.logRequest(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("endpoint unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		classification := c.classifier.Classify(resp.StatusCode, "")
		switch classification {
		case MissingCredentials:
			return NewLLMAuthError(4601, ErrMissingAPIKey.Message, fmt.Sprintf("Provider returned %d", resp.StatusCode), MissingCredentials)
		case InvalidCredentials:
			return NewLLMAuthError(4602, ErrInvalidAPIKey.Message, fmt.Sprintf("Provider returned %d", resp.StatusCode), InvalidCredentials)
		case RateLimited:
			return NewLLMAuthError(4603, ErrRateLimited.Message, fmt.Sprintf("Provider returned %d", resp.StatusCode), RateLimited)
		case ProviderError:
			return NewLLMAuthError(4604, ErrProviderError.Message, fmt.Sprintf("Provider returned %d", resp.StatusCode), ProviderError)
		default:
			return fmt.Errorf("endpoint returned status %d", resp.StatusCode)
		}
	}

	return nil
}
