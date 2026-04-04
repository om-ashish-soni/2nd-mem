package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	copilotTokenEndpoint = "https://api.github.com/copilot_internal/v2/token"
	copilotAPIBaseURL    = "https://api.githubcopilot.com"
)

// CopilotSessionTokenResponse is the response from the Copilot token endpoint
type CopilotSessionTokenResponse struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
}

// CopilotTokenManager manages the 3-layer Copilot token system.
// It exchanges a long-lived GitHub token (PAT or OAuth) for a short-lived
// Copilot session token (~30 min) and refreshes it automatically.
type CopilotTokenManager struct {
	githubToken  string // long-lived PAT (ghp_) or OAuth token (ghu_)
	sessionToken string // short-lived Copilot session token (tid=...)
	expiresAt    time.Time
	mu           sync.Mutex
	httpClient   *http.Client
}

// NewCopilotTokenManager creates a new token manager with the given GitHub token.
func NewCopilotTokenManager(githubToken string) *CopilotTokenManager {
	return &CopilotTokenManager{
		githubToken: githubToken,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetSessionToken returns a valid Copilot session token, refreshing if necessary.
// Thread-safe via sync.Mutex.
func (m *CopilotTokenManager) GetSessionToken() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Refresh 2 minutes before actual expiry to avoid edge cases
	if m.sessionToken != "" && time.Now().Before(m.expiresAt.Add(-2*time.Minute)) {
		return m.sessionToken, nil
	}

	return m.refreshLocked()
}

// refreshLocked exchanges the GitHub token for a new Copilot session token.
// Must be called with m.mu held.
func (m *CopilotTokenManager) refreshLocked() (string, error) {
	req, err := http.NewRequest("GET", copilotTokenEndpoint, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+m.githubToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "GitHubCopilot/1.200.0")
	req.Header.Set("Editor-Version", "vscode/1.96.0")
	req.Header.Set("Editor-Plugin-Version", "copilot-chat/0.22.0")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to exchange for Copilot session token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Copilot token exchange failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var tokenResp CopilotSessionTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	if tokenResp.Token == "" {
		return "", fmt.Errorf("received empty session token from Copilot")
	}

	m.sessionToken = tokenResp.Token
	m.expiresAt = time.Unix(tokenResp.ExpiresAt, 0)

	return m.sessionToken, nil
}

// GetGitHubToken returns the stored GitHub token (for validation purposes).
func (m *CopilotTokenManager) GetGitHubToken() string {
	return m.githubToken
}

// IsTokenValid checks if the current session token is still valid.
func (m *CopilotTokenManager) IsTokenValid() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessionToken != "" && time.Now().Before(m.expiresAt)
}

// GetExpiresAt returns the session token expiry time.
func (m *CopilotTokenManager) GetExpiresAt() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.expiresAt
}

// ValidateGitHubToken checks if the GitHub token is valid and has Copilot access.
// Returns the subscription tier if valid.
func ValidateGitHubToken(githubToken string) (string, error) {
	req, err := http.NewRequest("GET", copilotTokenEndpoint, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create validation request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+githubToken)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to validate GitHub token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read validation response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub token validation failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	// Parse response to extract subscription info
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse validation response: %w", err)
	}

	// Try to determine subscription tier from response
	subscription := "Unknown"
	if org, ok := result["organization"].(map[string]interface{}); ok {
		if sub, ok := org["subscription_plan"].(string); ok {
			subscription = sub
		}
	} else if sub, ok := result["subscription_plan"].(string); ok {
		subscription = sub
	} else if sub, ok := result["plan_type"].(string); ok {
		subscription = sub
	}

	return subscription, nil
}
