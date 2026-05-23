package text2sql

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/prompt"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

// LLMGenerator generates SQL using a local LLM via langchaingo
type LLMGenerator struct {
	cfg *Config
	llm llms.Model
}

// NewLLMGenerator creates a new LLM generator with Ollama adapter
func NewLLMGenerator(cfg *Config) *LLMGenerator {
	return &LLMGenerator{cfg: cfg}
}

// initLLM lazily initializes the Ollama connection
func (lg *LLMGenerator) initLLM() error {
	if lg.llm != nil {
		return nil
	}

	llm, err := ollama.New(
		ollama.WithModel(lg.cfg.LLM.Model),
		ollama.WithServerURL(lg.cfg.LLM.Endpoint),
	)
	if err != nil {
		return fmt.Errorf("failed to connect to Ollama at %s (is it running?): %w", lg.cfg.LLM.Endpoint, err)
	}

	lg.llm = llm
	return nil
}

// Generate creates SQL from natural language and schema context
func (lg *LLMGenerator) Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}

	promptText := prompt.Build(dialect, query, schemas, dbInfo)

	// Add timeout to prevent hanging
	genCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	completion, err := llms.GenerateFromSinglePrompt(genCtx, lg.llm, promptText,
		llms.WithTemperature(lg.cfg.LLM.Temperature),
		llms.WithMaxTokens(lg.cfg.LLM.MaxTokens),
	)
	if err != nil {
		if genCtx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("LLM generation timed out after 30s (Ollama may be slow or unavailable)")
		}
		return "", fmt.Errorf("LLM generation failed: %w", err)
	}

	fmt.Printf("[LLM] Raw response length: %d\n", len(completion))
	if len(strings.TrimSpace(completion)) == 0 {
		return "", fmt.Errorf("LLM returned empty response. Please check: (1) Ollama is running, (2) model '%s' is pulled (run: ollama pull %s), (3) model has enough context window for the schema", lg.cfg.LLM.Model, lg.cfg.LLM.Model)
	}

	sql := extractSQL(completion)
	fmt.Printf("[LLM] Extracted SQL: %s\n", sql)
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
	return lg.generateFromPrompt(ctx, promptText)
}

// generateFromPrompt is the internal implementation for all generation methods
func (lg *LLMGenerator) generateFromPrompt(ctx context.Context, promptText string) (string, error) {
	genCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	completion, err := llms.GenerateFromSinglePrompt(genCtx, lg.llm, promptText,
		llms.WithTemperature(lg.cfg.LLM.Temperature),
		llms.WithMaxTokens(lg.cfg.LLM.MaxTokens),
	)
	if err != nil {
		if genCtx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("LLM generation timed out after 30s (Ollama may be slow or unavailable)")
		}
		return "", fmt.Errorf("LLM generation failed: %w", err)
	}

	if len(strings.TrimSpace(completion)) == 0 {
		return "", fmt.Errorf("LLM returned empty response. Please check: (1) Ollama is running, (2) model '%s' is pulled (run: ollama pull %s), (3) model has enough context window for the schema", lg.cfg.LLM.Model, lg.cfg.LLM.Model)
	}

	return extractSQL(completion), nil
}

// extractSQL cleans LLM output to extract raw SQL
func extractSQL(raw string) string {
	raw = strings.TrimSpace(raw)

	// Remove markdown code blocks
	if strings.HasPrefix(raw, "```sql") {
		raw = strings.TrimPrefix(raw, "```sql")
		raw = strings.TrimSpace(raw)
	}
	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSpace(raw)
	}
	if strings.HasSuffix(raw, "```") {
		raw = strings.TrimSuffix(raw, "```")
		raw = strings.TrimSpace(raw)
	}

	// Extract just the first SQL statement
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
