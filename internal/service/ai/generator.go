package ai

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/dataagent/desktop/internal/model"
)

// Generator handles SQL generation from natural language
type Generator struct {
	mcpAdapter *MCPAdapter
	mockLLM    *MockLLM
	useMock    bool
}

// NewGenerator creates a new SQL generator
func NewGenerator(mcpAdapter *MCPAdapter, mockLLM *MockLLM, useMock bool) *Generator {
	return &Generator{
		mcpAdapter: mcpAdapter,
		mockLLM:    mockLLM,
		useMock:    useMock,
	}
}

// GenerationResult represents the result of SQL generation
type GenerationResult struct {
	SQL               string
	VisualizationType string
	Title             string
	Explanation       string
}

// Generate creates SQL from natural language using the configured backend
func (g *Generator) Generate(ctx MCPContext, question string) (*GenerationResult, error) {
	if g.useMock && g.mockLLM != nil {
		return g.generateMock(question)
	}
	return g.generateReal(ctx, question)
}

// GenerateWithModel creates SQL using a specific model configuration
func (g *Generator) GenerateWithModel(ctx MCPContext, question string, modelConfig *model.ModelConfiguration) (*GenerationResult, error) {
	log.Printf("[LLM] Using model: %s (provider=%s, baseURL=%s, modelID=%s)",
		modelConfig.Name, modelConfig.Provider, modelConfig.BaseURL, modelConfig.ModelIdentifier)

	if g.useMock && g.mockLLM != nil {
		return g.generateMock(question)
	}
	// In future iterations, this will route to the specific model endpoint
	return g.generateReal(ctx, question)
}

func (g *Generator) generateMock(question string) (*GenerationResult, error) {
	response, err := g.mockLLM.GenerateSQL(question)
	if err != nil {
		return nil, err
	}

	return g.parseResponse(response)
}

func (g *Generator) generateReal(ctx MCPContext, question string) (*GenerationResult, error) {
	// Filter context per Data Sovereignty principle
	g.mcpAdapter.FilterContext(&ctx)

	resp, err := g.mcpAdapter.SendContext(ctx, question)
	if err != nil {
		return nil, err
	}

	return &GenerationResult{
		SQL:               resp.SQL,
		VisualizationType: resp.VisualizationType,
		Title:             resp.Title,
		Explanation:       resp.Explanation,
	}, nil
}

func (g *Generator) parseResponse(response string) (*GenerationResult, error) {
	var result struct {
		SQL               string `json:"sql"`
		VisualizationType string `json:"visualization"`
		Title             string `json:"title"`
	}

	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("failed to parse mock response: %w", err)
	}

	return &GenerationResult{
		SQL:               result.SQL,
		VisualizationType: result.VisualizationType,
		Title:             result.Title,
	}, nil
}
