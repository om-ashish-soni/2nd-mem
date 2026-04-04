package providers

// LLMProvider defines the interface for LLM API providers
type LLMProvider interface {
	Complete(systemPrompt string, userPrompt string) (string, error)
}
