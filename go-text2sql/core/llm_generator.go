package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/internal/prompt"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

// LLMGenerator generates SQL using a local LLM via langchaingo
type LLMGenerator struct {
	cfg *config.Config
	llm llms.Model
}

// NewLLMGenerator creates a new LLM generator with Ollama adapter
func NewLLMGenerator(cfg *config.Config) *LLMGenerator {
	lg := &LLMGenerator{cfg: cfg}
	// Lazy initialization - connect on first use
	return lg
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
		return fmt.Errorf("failed to connect to Ollama at %s: %w", lg.cfg.LLM.Endpoint, err)
	}

	lg.llm = llm
	return nil
}

// Generate creates SQL from natural language and schema context
func (lg *LLMGenerator) Generate(ctx context.Context, dialect string, query string, schemas map[string]string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}

	promptText := prompt.Build(dialect, query, schemas)

	completion, err := llms.GenerateFromSinglePrompt(ctx, lg.llm, promptText,
		llms.WithTemperature(lg.cfg.LLM.Temperature),
		llms.WithMaxTokens(lg.cfg.LLM.MaxTokens),
	)
	if err != nil {
		return "", fmt.Errorf("LLM generation failed: %w", err)
	}

	return extractSQL(completion), nil
}

// GenerateWithContext generates SQL with additional context (for self-correction)
func (lg *LLMGenerator) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, context string) (string, error) {
	if err := lg.initLLM(); err != nil {
		return "", err
	}

	promptText := prompt.BuildWithContext(dialect, query, schemas, context)

	completion, err := llms.GenerateFromSinglePrompt(ctx, lg.llm, promptText,
		llms.WithTemperature(lg.cfg.LLM.Temperature),
		llms.WithMaxTokens(lg.cfg.LLM.MaxTokens),
	)
	if err != nil {
		return "", fmt.Errorf("LLM generation failed: %w", err)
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
