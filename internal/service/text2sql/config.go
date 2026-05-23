package text2sql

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
	MaxCandidateTables  int     `yaml:"max_candidate_tables"`
	FuzzyMatchThreshold float64 `yaml:"fuzzy_match_threshold"`
	ExpandForeignKeys   bool    `yaml:"expand_foreign_keys"`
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
