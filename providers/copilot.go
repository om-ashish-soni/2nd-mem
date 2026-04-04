package providers

import (
	"context"
	"fmt"

	openai "github.com/sashabaranov/go-openai"
)

// CopilotProvider implements LLMProvider for GitHub Copilot
type CopilotProvider struct {
	client *openai.Client
	model  string
}

// NewCopilotProvider creates a new GitHub Copilot provider
func NewCopilotProvider(token string) *CopilotProvider {
	config := openai.DefaultConfig(token)
	config.BaseURL = "https://api.githubcopilot.com"
	client := openai.NewClientWithConfig(config)
	return &CopilotProvider{
		client: client,
		model:  "gpt-4o",
	}
}

// Complete sends a completion request to GitHub Copilot
func (p *CopilotProvider) Complete(systemPrompt, userPrompt string) (string, error) {
	resp, err := p.client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: p.model,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleSystem,
					Content: systemPrompt,
				},
				{
					Role:    openai.ChatMessageRoleUser,
					Content: userPrompt,
				},
			},
		},
	)

	if err != nil {
		return "", fmt.Errorf("Copilot API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from Copilot")
	}

	return resp.Choices[0].Message.Content, nil
}
