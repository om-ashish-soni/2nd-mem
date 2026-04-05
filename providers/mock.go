package providers

import (
	"fmt"
	"strings"
)

// MockProvider provides predetermined responses for testing
type MockProvider struct {
	responses map[string]string
	callCount int
}

func NewMockProvider() *MockProvider {
	return &MockProvider{
		responses: make(map[string]string),
		callCount: 0,
	}
}

func (m *MockProvider) AddResponse(prompt string, response string) {
	m.responses[prompt] = response
}

func (m *MockProvider) Complete(systemPrompt string, userPrompt string) (string, error) {
	m.callCount++
	key := systemPrompt + "|" + userPrompt

	// Return mock metadata extraction response for graph testing
	if strings.Contains(userPrompt, "Extract metadata from this knowledge document") {
		return `{
			"title": "Mock Document Title",
			"summary": "This is a mock summary for testing purposes.",
			"keywords": ["mock", "test", "beta"],
			"tags": ["testing", "development"]
		}`, nil
	}

	// Return mock classification response
	if strings.Contains(userPrompt, "classify this content") || strings.Contains(userPrompt, "Classify this content") {
		return `{
			"topic": "engineering/tools",
			"confidence": 0.95,
			"reasoning": "Content is about development tools and editors"
		}`, nil
	}

	// Return mock synthesis response
	if strings.Contains(userPrompt, "Synthesize a Direct answer") {
		return "Based on the knowledge base, this is a mock answer for testing the LORE-GRAPH functionality.", nil
	}

	// Fallback response
	if response, exists := m.responses[key]; exists {
		return response, nil
	}

	return fmt.Sprintf("Mock response #%d for testing", m.callCount), nil
}
