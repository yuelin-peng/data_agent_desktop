package model

// ThemeConfig represents visual appearance settings
type ThemeConfig struct {
	ColorScheme string `json:"color_scheme"` // "light" | "dark" | "system"
	FontSize    string `json:"font_size"`    // "small" | "medium" | "large"
	Density     string `json:"density"`      // "compact" | "comfortable"
	AccentColor string `json:"accent_color"` // hex color
}

// LLMConfig represents language model settings
type LLMConfig struct {
	DefaultModel string  `json:"default_model"`
	Temperature  float64 `json:"temperature"`
	MaxTokens    int     `json:"max_tokens"`
	Provider     string  `json:"provider"`
}

// SystemConfig represents application-wide operational settings
type SystemConfig struct {
	AutoSaveInterval     int    `json:"auto_save_interval"` // seconds
	StartupBehavior      string `json:"startup_behavior"`   // "last_session" | "new_session" | "welcome"
	DefaultDataDirectory string `json:"default_data_directory"`
	TelemetryEnabled     bool   `json:"telemetry_enabled"`
}

// AppConfigFile represents the JSON configuration file structure
type AppConfigFile struct {
	Version         string          `json:"version"`
	Theme           ThemeConfig     `json:"theme"`
	LLM             LLMConfig       `json:"llm"`
	System          SystemConfig    `json:"system"`
	ActiveProviders ActiveProviders `json:"active_providers"`
}

// DefaultConfig returns a new config with default values
func DefaultConfig() *AppConfigFile {
	return &AppConfigFile{
		Version: "1.0",
		Theme: ThemeConfig{
			ColorScheme: "system",
			FontSize:    "medium",
			Density:     "comfortable",
			AccentColor: "#3b82f6",
		},
		LLM: LLMConfig{
			DefaultModel: "gpt-4",
			Temperature:  0.7,
			MaxTokens:    2048,
			Provider:     "openai",
		},
		System: SystemConfig{
			AutoSaveInterval:     5,
			StartupBehavior:      "welcome",
			DefaultDataDirectory: "",
			TelemetryEnabled:     false,
		},
		ActiveProviders: ActiveProviders{
			DB:  "postgres",
			LLM: "openai-compatible",
		},
	}
}
