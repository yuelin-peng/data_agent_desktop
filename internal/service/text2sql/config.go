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
	Provider      string            `yaml:"provider"`
	Endpoint      string            `yaml:"endpoint"`
	Model         string            `yaml:"model"`
	APIKey        string            `yaml:"api_key"`
	CustomHeaders map[string]string `yaml:"custom_headers"`
	Temperature   float64           `yaml:"temperature"`
	MaxTokens     int               `yaml:"max_tokens"`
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
	// Cache settings
	CacheMaxEntries int `yaml:"cache_max_entries"`
	CacheTTLSeconds int `yaml:"cache_ttl_seconds"`
	// Retry settings
	MaxRetries     int `yaml:"max_retries"`
	RetryBackoffMs int `yaml:"retry_backoff_ms"`
	// Robustness
	CircuitBreakerThreshold    int `yaml:"circuit_breaker_threshold"`
	CircuitBreakerResetSeconds int `yaml:"circuit_breaker_reset_seconds"`
	// Accuracy
	EnableConfidenceScoring bool `yaml:"enable_confidence_scoring"`
	EnableFewShotPrompts    bool `yaml:"enable_few_shot_prompts"`
	// Scope
	EnableColumnLevel bool `yaml:"enable_column_level"`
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
	if c.CacheMaxEntries < 1 || c.CacheMaxEntries > 10000 {
		return fmt.Errorf("cache_max_entries must be between 1 and 10000, got %d", c.CacheMaxEntries)
	}
	if c.CacheTTLSeconds < 1 || c.CacheTTLSeconds > 3600 {
		return fmt.Errorf("cache_ttl_seconds must be between 1 and 3600, got %d", c.CacheTTLSeconds)
	}
	if c.MaxRetries < 0 || c.MaxRetries > 5 {
		return fmt.Errorf("max_retries must be between 0 and 5, got %d", c.MaxRetries)
	}
	if c.RetryBackoffMs < 100 || c.RetryBackoffMs > 10000 {
		return fmt.Errorf("retry_backoff_ms must be between 100 and 10000, got %d", c.RetryBackoffMs)
	}
	if c.CircuitBreakerThreshold < 1 || c.CircuitBreakerThreshold > 20 {
		return fmt.Errorf("circuit_breaker_threshold must be between 1 and 20, got %d", c.CircuitBreakerThreshold)
	}
	if c.CircuitBreakerResetSeconds < 1 || c.CircuitBreakerResetSeconds > 300 {
		return fmt.Errorf("circuit_breaker_reset_seconds must be between 1 and 300, got %d", c.CircuitBreakerResetSeconds)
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
				Enabled:                    true,
				TimeoutSeconds:             10,
				MaxTablesPerCall:           50,
				BypassThreshold:            5,
				UseKeywordPreFilter:        true,
				CacheMaxEntries:            1000,
				CacheTTLSeconds:            300,
				MaxRetries:                 2,
				RetryBackoffMs:             1000,
				CircuitBreakerThreshold:    5,
				CircuitBreakerResetSeconds: 30,
				EnableConfidenceScoring:    true,
				EnableFewShotPrompts:       true,
				EnableColumnLevel:          false,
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
