package text2sql

import (
	"fmt"
	"time"
)

// SamplingConfig configures data sampling behavior per connection
type SamplingConfig struct {
	Enabled         bool   `yaml:"enabled" json:"enabled"`
	MaxRowsPerTable int    `yaml:"max_rows_per_table" json:"max_rows_per_table"`
	MaxEnumValues   int    `yaml:"max_enum_values" json:"max_enum_values"`
	PIIFilterLevel  string `yaml:"pii_filter_level" json:"pii_filter_level"`
	TimeoutSeconds  int    `yaml:"timeout_seconds" json:"timeout_seconds"`
	RefreshInterval int    `yaml:"refresh_interval" json:"refresh_interval"` // hours
}

// DefaultSamplingConfig returns the default sampling configuration
func DefaultSamplingConfig() *SamplingConfig {
	return &SamplingConfig{
		Enabled:         true,
		MaxRowsPerTable: 100,
		MaxEnumValues:   50,
		PIIFilterLevel:  "moderate",
		TimeoutSeconds:  30,
		RefreshInterval: 24,
	}
}

// Validate checks that sampling configuration values are within acceptable bounds
func (c *SamplingConfig) Validate() error {
	if c.MaxRowsPerTable < 1 || c.MaxRowsPerTable > 1000 {
		return fmt.Errorf("max_rows_per_table must be between 1 and 1000, got %d", c.MaxRowsPerTable)
	}
	if c.MaxEnumValues < 1 || c.MaxEnumValues > 200 {
		return fmt.Errorf("max_enum_values must be between 1 and 200, got %d", c.MaxEnumValues)
	}
	if c.TimeoutSeconds < 1 || c.TimeoutSeconds > 300 {
		return fmt.Errorf("timeout_seconds must be between 1 and 300, got %d", c.TimeoutSeconds)
	}
	if c.PIIFilterLevel != "strict" && c.PIIFilterLevel != "moderate" && c.PIIFilterLevel != "off" {
		return fmt.Errorf("pii_filter_level must be strict, moderate, or off, got %s", c.PIIFilterLevel)
	}
	return nil
}

// SampleDataTimeout returns the context timeout duration for sampling operations
func (c *SamplingConfig) SampleDataTimeout() time.Duration {
	return time.Duration(c.TimeoutSeconds) * time.Second
}
