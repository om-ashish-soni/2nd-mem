package providers

import (
	"context"
	"fmt"
	"net/http"

	openai "github.com/sashabaranov/go-openai"
)

// copilotHTTPClient wraps an http.Client and injects VSCode-like headers.
type copilotHTTPClient struct {
	inner *http.Client
}

func (c *copilotHTTPClient) Do(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "GitHubCopilot/1.200.0")
	req.Header.Set("Editor-Version", "vscode/1.96.0")
	req.Header.Set("Editor-Plugin-Version", "copilot-chat/0.22.0")
	return c.inner.Do(req)
}

// CopilotProvider implements LLMProvider for GitHub Copilot.
// It uses the CopilotTokenManager to handle session token refresh automatically.
type CopilotProvider struct {
	client       *openai.Client
	model        string
	tokenManager *CopilotTokenManager
}

// NewCopilotProvider creates a new GitHub Copilot provider.
// It takes a GitHub token (PAT or OAuth) and manages session token exchange/refresh internally.
func NewCopilotProvider(githubToken string, model string) (*CopilotProvider, error) {
	if githubToken == "" {
		return nil, fmt.Errorf("GitHub token is required for Copilot")
	}
	if model == "" {
		model = "claude-haiku-4-5"
	}

	tokenManager := NewCopilotTokenManager(githubToken)

	// Get initial session token
	sessionToken, err := tokenManager.GetSessionToken()
	if err != nil {
		return nil, fmt.Errorf("failed to obtain Copilot session token: %w", err)
	}

	config := openai.DefaultConfig(sessionToken)
	config.BaseURL = copilotAPIBaseURL
	config.HTTPClient = &copilotHTTPClient{inner: &http.Client{Timeout: tokenManager.httpClient.Timeout}}
	client := openai.NewClientWithConfig(config)

	return &CopilotProvider{
		client:       client,
		model:        model,
		tokenManager: tokenManager,
	}, nil
}

// Complete sends a completion request to GitHub Copilot.
// If the session token has expired, it refreshes automatically.
func (p *CopilotProvider) Complete(systemPrompt, userPrompt string) (string, error) {
	resp, err := p.doCompletion(systemPrompt, userPrompt)
	if err != nil {
		// If we get an auth error, try refreshing the token and retry once
		if isAuthError(err) {
			refreshErr := p.refreshClient()
			if refreshErr != nil {
				return "", fmt.Errorf("Copilot session token refresh failed: %w", refreshErr)
			}
			resp2, err2 := p.doCompletion(systemPrompt, userPrompt)
			if err2 != nil {
				return "", fmt.Errorf("Copilot API error after retry: %w", err2)
			}
			if len(resp2.Choices) == 0 {
				return "", fmt.Errorf("no response from Copilot after retry")
			}
			return resp2.Choices[0].Message.Content, nil
		}
		return "", fmt.Errorf("Copilot API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from Copilot")
	}

	return resp.Choices[0].Message.Content, nil
}

// doCompletion performs the actual chat completion request.
func (p *CopilotProvider) doCompletion(systemPrompt, userPrompt string) (openai.ChatCompletionResponse, error) {
	return p.client.CreateChatCompletion(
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
}

// refreshClient gets a new session token and updates the client.
func (p *CopilotProvider) refreshClient() error {
	sessionToken, err := p.tokenManager.GetSessionToken()
	if err != nil {
		return err
	}

	config := openai.DefaultConfig(sessionToken)
	config.BaseURL = copilotAPIBaseURL
	config.HTTPClient = &copilotHTTPClient{inner: &http.Client{}}
	p.client = openai.NewClientWithConfig(config)
	return nil
}

// isAuthError checks if the error is likely due to an expired/invalid session token.
func isAuthError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return containsAny(msg, "401", "403", "unauthorized", "expired", "invalid token", "authentication")
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// GetModel returns the current model name.
func (p *CopilotProvider) GetModel() string {
	return p.model
}

// GetTokenManager returns the underlying token manager (for testing/inspection).
func (p *CopilotProvider) GetTokenManager() *CopilotTokenManager {
	return p.tokenManager
}
