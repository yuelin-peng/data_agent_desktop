package llm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// LocalDiscovery handles detection of locally installed LLM models
type LocalDiscovery struct {
	httpClient *http.Client
}

// NewLocalDiscovery creates a new local model discovery service
func NewLocalDiscovery() *LocalDiscovery {
	return &LocalDiscovery{
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// DiscoverOllama checks for Ollama models at the default endpoint
func (d *LocalDiscovery) DiscoverOllama() ([]*model.LocalModelInfo, error) {
	resp, err := d.httpClient.Get("http://localhost:11434/api/tags")
	if err != nil {
		return nil, nil // Ollama not running, return empty
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil
	}

	var result struct {
		Models []struct {
			Name   string `json:"name"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse Ollama response: %w", err)
	}

	var models []*model.LocalModelInfo
	for _, m := range result.Models {
		models = append(models, &model.LocalModelInfo{
			Name:      m.Name,
			Provider:  "ollama",
			BaseURL:   "http://localhost:11434",
			Size:      formatSize(m.Size),
			IsRunning: true,
		})
	}

	return models, nil
}

// DiscoverGeneric checks for generic OpenAI-compatible local endpoints
func (d *LocalDiscovery) DiscoverGeneric() ([]*model.LocalModelInfo, error) {
	// Common local API ports to check
	ports := []int{1234, 5000, 8000, 8080}
	var models []*model.LocalModelInfo

	for _, port := range ports {
		baseURL := fmt.Sprintf("http://localhost:%d/v1", port)
		resp, err := d.httpClient.Get(baseURL + "/models")
		if err != nil {
			continue
		}
		resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			models = append(models, &model.LocalModelInfo{
				Name:      fmt.Sprintf("Local API (port %d)", port),
				Provider:  "generic",
				BaseURL:   baseURL,
				IsRunning: true,
			})
		}
	}

	return models, nil
}

// DiscoverAll scans for all local models
func (d *LocalDiscovery) DiscoverAll() ([]*model.LocalModelInfo, error) {
	var allModels []*model.LocalModelInfo

	ollamaModels, _ := d.DiscoverOllama()
	allModels = append(allModels, ollamaModels...)

	genericModels, _ := d.DiscoverGeneric()
	allModels = append(allModels, genericModels...)

	return allModels, nil
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
