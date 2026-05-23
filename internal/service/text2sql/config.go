package text2sql

import "fmt"

// Config holds the text2sql skill configuration
type Config struct {
	LLM       LLMConfig       `yaml:"llm"`
	Discovery DiscoveryConfig `yaml:"discovery"`
	Security  SecurityConfig  `yaml:"security"`
	Execution ExecutionConfig `yaml:"execution"`
	Sampling  SamplingConfig  `yaml:"sampling"`
}

// LLMConfig configures the LLM provider
type LLMConfig struct {
	Provider    string  `yaml:"provider"`
	Endpoint    string  `yaml:"endpoint"`
	Model       string  `yaml:"model"`
	Temperature float64 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
}

// DiscoveryConfig configures table discovery
type DiscoveryConfig struct {
	MaxCandidateTables  int             `yaml:"max_candidate_tables"`
	FuzzyMatchThreshold float64         `yaml:"fuzzy_match_threshold"`
	ExpandForeignKeys   bool            `yaml:"expand_foreign_keys"`
	Relevance           RelevanceConfig `yaml:"relevance"`
}

// RelevanceConfig configures LLM-powered table relevance assessment
type RelevanceConfig struct {
	Enabled             bool `yaml:"enabled"`
	TimeoutSeconds      int  `yaml:"timeout_seconds"`
	MaxTablesPerCall    int  `yaml:"max_tables_per_call"`
	BypassThreshold     int  `yaml:"bypass_threshold"`
	UseKeywordPreFilter bool `yaml:"use_keyword_prefilter"`
}

// SecurityConfig configures security settings
type SecurityConfig struct {
	Mode              string   `yaml:"mode"`
	AllowedOperations []string `yaml:"allowed_operations"`
	ForbiddenKeywords []string `yaml:"forbidden_keywords"`
	MaxRows           int      `yaml:"max_rows"`
}

// ExecutionConfig configures execution settings
type ExecutionConfig struct {
	TimeoutSeconds int `yaml:"timeout_seconds"`
	MaxRetries     int `yaml:"max_retries"`
}

// Validate checks that all configuration values are within acceptable bounds
func (c *RelevanceConfig) Validate() error {
	if c.TimeoutSeconds < 1 || c.TimeoutSeconds > 60 {
		return fmt.Errorf("relevance timeout must be between 1 and 60 seconds, got %d", c.TimeoutSeconds)
	}
	if c.MaxTablesPerCall < 1 || c.MaxTablesPerCall > 100 {
		return fmt.Errorf("max_tables_per_call must be between 1 and 100, got %d", c.MaxTablesPerCall)
	}
	if c.BypassThreshold < 1 || c.BypassThreshold > 20 {
		return fmt.Errorf("bypass_threshold must be between 1 and 20, got %d", c.BypassThreshold)
	}
	return nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		LLM: LLMConfig{
			Provider:    "ollama",
			Endpoint:    "http://localhost:11434",
			Model:       "codellama:7b-instruct",
			Temperature: 0.1,
			MaxTokens:   2048,
		},
		Discovery: DiscoveryConfig{
			MaxCandidateTables:  10,
			FuzzyMatchThreshold: 0.3,
			ExpandForeignKeys:   true,
			Relevance: RelevanceConfig{
				Enabled:             true,
				TimeoutSeconds:      10,
				MaxTablesPerCall:    50,
				BypassThreshold:     5,
				UseKeywordPreFilter: true,
			},
		},
		Security: SecurityConfig{
			Mode:              "read_only",
			AllowedOperations: []string{"SELECT"},
			ForbiddenKeywords: []string{"DROP", "DELETE", "INSERT", "UPDATE", "ALTER", "TRUNCATE"},
			MaxRows:           100,
		},
		Execution: ExecutionConfig{
			TimeoutSeconds: 10,
			MaxRetries:     3,
		},
		Sampling: *DefaultSamplingConfig(),
	}
}
