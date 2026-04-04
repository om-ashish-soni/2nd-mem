package providers

import (
	"strings"
	"testing"
)

func TestCopilotTokenManager_NewManager(t *testing.T) {
	tm := NewCopilotTokenManager("ghp_test123")
	if tm == nil {
		t.Fatal("Token manager is nil")
	}
	if tm.GetGitHubToken() != "ghp_test123" {
		t.Errorf("Expected githubToken to be 'ghp_test123', got '%s'", tm.GetGitHubToken())
	}
}

func TestCopilotTokenManager_InitialState(t *testing.T) {
	tm := NewCopilotTokenManager("ghp_test123")

	// Should not have a valid token initially
	if tm.IsTokenValid() {
		t.Error("Expected token to be invalid initially")
	}

	// ExpiresAt should be zero time
	if !tm.GetExpiresAt().IsZero() {
		t.Error("Expected expiresAt to be zero initially")
	}
}

func TestCopilotTokenManager_GetSessionToken_InvalidToken(t *testing.T) {
	tm := NewCopilotTokenManager("ghp_invalid_token")

	_, err := tm.GetSessionToken()
	if err == nil {
		t.Error("Expected error with invalid token")
	}

	// Error should be descriptive
	if !strings.Contains(err.Error(), "failed") && !strings.Contains(err.Error(), "HTTP") {
		t.Errorf("Unexpected error message: %v", err)
	}
}

func TestCopilotTokenManager_GetSessionToken_EmptyToken(t *testing.T) {
	tm := NewCopilotTokenManager("")

	_, err := tm.GetSessionToken()
	if err == nil {
		t.Error("Expected error with empty token")
	}
}

func TestValidateGitHubToken_EmptyToken(t *testing.T) {
	_, err := ValidateGitHubToken("")
	if err == nil {
		t.Error("Expected error with empty token")
	}
}

func TestValidateGitHubToken_InvalidToken(t *testing.T) {
	_, err := ValidateGitHubToken("ghp_invalid_token_12345")
	if err == nil {
		t.Error("Expected error with invalid token")
	}
}

func TestCopilotProvider_NewProvider_EmptyToken(t *testing.T) {
	_, err := NewCopilotProvider("", "gpt-4o")
	if err == nil {
		t.Error("Expected error with empty token")
	}
	if !strings.Contains(err.Error(), "required") {
		t.Errorf("Expected 'required' in error message, got: %v", err)
	}
}

func TestCopilotProvider_NewProvider_DefaultModel(t *testing.T) {
	// This will fail to get a session token with a fake token,
	// but we can verify the constructor logic
	_, err := NewCopilotProvider("ghp_fake_token", "")
	if err == nil {
		t.Error("Expected error with fake token")
	}
	// The error should be about session token exchange, not model validation
	if strings.Contains(err.Error(), "model") {
		t.Errorf("Should not fail on empty model (should use default), got: %v", err)
	}
}

func TestCopilotProvider_NewProvider_WithModel(t *testing.T) {
	_, err := NewCopilotProvider("ghp_fake_token", "claude-sonnet-4-5")
	// Will fail on session token, but model should be accepted
	if err == nil {
		t.Error("Expected error with fake token")
	}
	if strings.Contains(err.Error(), "model") && !strings.Contains(err.Error(), "session") {
		t.Errorf("Should not fail on valid model, got: %v", err)
	}
}
