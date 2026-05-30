package llm

// OpenAICompatibleStrategy implements LLMStrategy for OpenAI-compatible APIs.
type OpenAICompatibleStrategy struct {
	providerType string
	displayName  string
	client       *Client
}

// NewOpenAICompatibleStrategy creates a new OpenAI-compatible strategy.
func NewOpenAICompatibleStrategy(providerType, displayName string, client *Client) *OpenAICompatibleStrategy {
	return &OpenAICompatibleStrategy{
		providerType: providerType,
		displayName:  displayName,
		client:       client,
	}
}

// ProviderType returns the provider type identifier.
func (s *OpenAICompatibleStrategy) ProviderType() string {
	return s.providerType
}

// DisplayName returns the human-readable name.
func (s *OpenAICompatibleStrategy) DisplayName() string {
	return s.displayName
}

// SendChat sends messages to the LLM and returns the response.
func (s *OpenAICompatibleStrategy) SendChat(config StrategyConfig, messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error) {
	return s.client.SendChat(
		config.BaseURL,
		config.ModelIdentifier,
		config.APIKey,
		messages,
		temperature,
		maxTokens,
		config.CustomHeaders,
	)
}

// TestEndpoint validates that the endpoint is reachable.
func (s *OpenAICompatibleStrategy) TestEndpoint(config StrategyConfig) error {
	return s.client.TestEndpoint(config.BaseURL, config.CustomHeaders)
}

// TestEndpointWithAuth validates the endpoint with an API key.
func (s *OpenAICompatibleStrategy) TestEndpointWithAuth(config StrategyConfig) error {
	return s.client.TestEndpointWithAuth(config.BaseURL, config.APIKey, config.CustomHeaders)
}

// SupportsStreaming returns whether the strategy supports streaming responses.
func (s *OpenAICompatibleStrategy) SupportsStreaming() bool {
	return false // TODO: Implement streaming support
}

// SupportsFunctionCalling returns whether the strategy supports function calling.
func (s *OpenAICompatibleStrategy) SupportsFunctionCalling() bool {
	return false // TODO: Implement function calling support
}
