package text2sql

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/llm"
	"github.com/dataagent/desktop/internal/service/text2sql/internal/prompt"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

// RetryCallback is called on each retry attempt
type RetryCallback func(attempt int, maxRetries int, backoff time.Duration)

// LLMGenerator generates SQL using either a local LLM (Ollama) or a universal OpenAI-compatible API
type LLMGenerator struct {
	cfg     *Config
	llm     llms.Model  // langchaingo model for Ollama
	client  *llm.Client // universal client for OpenAI-compatible APIs
	onRetry RetryCallback
}

// NewLLMGenerator creates a new LLM generator
func NewLLMGenerator(cfg *Config) *LLMGenerator {
	return &LLMGenerator{cfg: cfg}
}

// SetRetryCallback sets the callback invoked on each retry attempt
func (lg *LLMGenerator) SetRetryCallback(cb RetryCallback) {
	lg.onRetry = cb
}

// initLLM lazily initializes the LLM connection (Ollama or universal)
func (lg *LLMGenerator) initLLM() error {
	if lg.llm != nil || lg.client != nil {
		return nil
	}

	if lg.cfg.LLM.Provider == "ollama" {
		ollm, err := ollama.New(
			ollama.WithModel(lg.cfg.LLM.Model),
			ollama.WithServerURL(lg.cfg.LLM.Endpoint),
		)
		if err != nil {
			return fmt.Errorf("failed to connect to Ollama at %s (is it running?): %w", lg.cfg.LLM.Endpoint, err)
		}
		lg.llm = ollm
	} else {
		lg.client = llm.NewClient()
	}
	return nil
}

// Generate creates SQL from natural language and schema context
func (lg *LLMGenerator) Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}

	promptText := prompt.Build(dialect, query, schemas, dbInfo)
	sql, err := lg.generateFromPrompt(ctx, promptText)
	if err != nil {
		return "", err
	}

	log.Printf("[LLM] Extracted SQL: %s\n", sql)
	return sql, nil
}

// GenerateWithContext generates SQL with additional context (for self-correction)
func (lg *LLMGenerator) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string, correctionContext string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}

	promptText := prompt.BuildWithContext(dialect, query, schemas, dbInfo, correctionContext)

	return lg.generateFromPrompt(ctx, promptText)
}

// GenerateFromPrompt generates SQL from a pre-built prompt string
func (lg *LLMGenerator) GenerateFromPrompt(ctx context.Context, promptText string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}
	raw, err := lg.generateFromPrompt(ctx, promptText)
	if err != nil {
		return "", err
	}
	return extractSQL(raw), nil
}

// GenerateRawFromPrompt generates raw text from a pre-built prompt without SQL extraction.
// Used for non-SQL tasks like relevance assessment where the response is JSON.
func (lg *LLMGenerator) GenerateRawFromPrompt(ctx context.Context, promptText string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}
	return lg.generateFromPrompt(ctx, promptText)
}

// generateFromPrompt is the internal implementation for all generation methods
// It includes retry logic with exponential backoff for transient errors.
func (lg *LLMGenerator) generateFromPrompt(ctx context.Context, promptText string) (string, error) {
	maxRetries := lg.cfg.Execution.MaxRetries
	if maxRetries <= 0 {
		maxRetries = 3
	}

	log.Printf("[LLM] Prompt length: %d chars\n", len(promptText))
	log.Printf("[LLM] Prompt:\n%s\n", promptText)

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		var completion string
		var err error

		if lg.llm != nil {
			// Ollama path via langchaingo
			completion, err = lg.generateWithOllama(ctx, promptText)
		} else {
			// Universal OpenAI-compatible API path
			completion, err = lg.generateWithUniversalClient(ctx, promptText)
		}

		if err == nil {
			if len(strings.TrimSpace(completion)) == 0 {
				return "", fmt.Errorf("LLM returned empty response. Please check: (1) service is running, (2) model '%s' is available, (3) model has enough context window for the schema", lg.cfg.LLM.Model)
			}
			if attempt > 0 {
				log.Printf("[LLM] Generation succeeded after %d retry(s)\n", attempt)
			}
			log.Printf("[LLM] Raw response length: %d chars\n", len(completion))
			return completion, nil
		}

		lastErr = err

		// Pass through structured auth errors without wrapping
		var authErr *llm.LLMAuthError
		if errors.As(err, &authErr) {
			return "", err
		}

		if !isRetryableError(err) {
			// Non-retryable error, fail immediately
			return "", fmt.Errorf("LLM generation failed: %w", err)
		}

		if attempt < maxRetries {
			backoff := time.Duration(1<<attempt) * time.Second // 1s, 2s, 4s, ...
			log.Printf("[LLM] Retryable error on attempt %d/%d (%v), retrying in %v...\n", attempt+1, maxRetries, err, backoff)
			if lg.onRetry != nil {
				lg.onRetry(attempt+1, maxRetries, backoff)
			}
			select {
			case <-time.After(backoff):
				// continue to next retry
			case <-ctx.Done():
				return "", fmt.Errorf("LLM generation cancelled during retry backoff: %w", ctx.Err())
			}
		}
	}

	return "", fmt.Errorf("LLM generation failed after %d attempt(s): %w", maxRetries+1, lastErr)
}

func (lg *LLMGenerator) generateWithOllama(ctx context.Context, promptText string) (string, error) {
	genCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	completion, err := llms.GenerateFromSinglePrompt(genCtx, lg.llm, promptText,
		llms.WithTemperature(lg.cfg.LLM.Temperature),
		llms.WithMaxTokens(lg.cfg.LLM.MaxTokens),
	)
	if err != nil {
		return "", err
	}
	return completion, nil
}

func (lg *LLMGenerator) generateWithUniversalClient(ctx context.Context, promptText string) (string, error) {
	messages := []llm.ChatMessage{
		{Role: "user", Content: promptText},
	}

	resp, err := lg.client.SendChat(
		lg.cfg.LLM.Endpoint,
		lg.cfg.LLM.Model,
		lg.cfg.LLM.APIKey,
		messages,
		lg.cfg.LLM.Temperature,
		lg.cfg.LLM.MaxTokens,
		lg.cfg.LLM.CustomHeaders,
	)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("LLM returned no choices")
	}

	return resp.Choices[0].Message.Content, nil
}

// extractSQL cleans LLM output to extract raw SQL
func extractSQL(raw string) string {
	raw = strings.TrimSpace(raw)

	// Try to find the first ```sql ... ``` code block
	if idx := strings.Index(raw, "```sql"); idx != -1 {
		blockStart := idx + len("```sql")
		if endIdx := strings.Index(raw[blockStart:], "```"); endIdx != -1 {
			sql := strings.TrimSpace(raw[blockStart : blockStart+endIdx])
			return cleanSQLLines(sql)
		}
	}

	// Try to find the first ``` ... ``` code block (without language tag)
	if idx := strings.Index(raw, "```"); idx != -1 {
		blockStart := idx + len("```")
		if endIdx := strings.Index(raw[blockStart:], "```"); endIdx != -1 {
			sql := strings.TrimSpace(raw[blockStart : blockStart+endIdx])
			return cleanSQLLines(sql)
		}
	}

	// Fallback: find the first line that looks like SQL and extract until blank line
	lines := strings.Split(raw, "\n")
	var sqlLines []string
	foundSQL := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if foundSQL {
				break // stop at first blank line after SQL starts
			}
			continue
		}
		if strings.HasPrefix(trimmed, "--") {
			continue
		}
		upper := strings.ToUpper(trimmed)
		if !foundSQL && (strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "WITH") || strings.HasPrefix(upper, "EXPLAIN")) {
			foundSQL = true
		}
		if foundSQL {
			sqlLines = append(sqlLines, line)
		}
	}

	if len(sqlLines) > 0 {
		return strings.Join(sqlLines, "\n")
	}

	// Last resort: only return cleaned text if it looks like SQL
	cleaned := cleanSQLLines(raw)
	if len(cleaned) > 0 {
		upper := strings.ToUpper(cleaned)
		if strings.HasPrefix(upper, "SELECT") || strings.HasPrefix(upper, "WITH") || strings.HasPrefix(upper, "EXPLAIN") {
			return cleaned
		}
	}
	return ""
}

// cleanSQLLines removes empty lines and SQL comments from raw SQL text
func cleanSQLLines(raw string) string {
	lines := strings.Split(raw, "\n")
	var sqlLines []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		sqlLines = append(sqlLines, line)
	}
	return strings.Join(sqlLines, "\n")
}
