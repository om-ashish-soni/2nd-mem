package agent

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ParseJSON extracts and parses JSON from LLM responses with robust handling
// It strips markdown code fences, conversational text, and validates required fields
func ParseJSON[T any](response string) (*T, error) {
	cleaned := extractJSON(response)
	if cleaned == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	var result T
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &result, nil
}

// ParseJSONWithRetry attempts to parse JSON from LLM response with retries
func ParseJSONWithRetry[T any](response string, maxRetries int, retryFunc func() (string, error)) (*T, error) {
	result, err := ParseJSON[T](response)
	if err == nil {
		return result, nil
	}

	for i := 0; i < maxRetries; i++ {
		time.Sleep(time.Duration(i+1) * time.Second)

		newResponse, retryErr := retryFunc()
		if retryErr != nil {
			return nil, fmt.Errorf("retry %d failed: %w", i+1, retryErr)
		}

		result, err = ParseJSON[T](newResponse)
		if err == nil {
			return result, nil
		}
	}

	return nil, fmt.Errorf("failed to parse JSON after %d retries", maxRetries)
}

// extractJSON extracts JSON from LLM response by stripping markdown and conversational text
func extractJSON(response string) string {
	response = strings.TrimSpace(response)

	// Try to find JSON in markdown code fence
	if idx := strings.Index(response, "```"); idx != -1 {
		// Find the end of the code fence
		startIdx := idx + 3
		// Skip language identifier if present
		if newlineIdx := strings.Index(response[startIdx:], "\n"); newlineIdx != -1 {
			startIdx = startIdx + newlineIdx + 1
		}

		endIdx := strings.Index(response[startIdx:], "```")
		if endIdx != -1 {
			return strings.TrimSpace(response[startIdx : startIdx+endIdx])
		}
	}

	// Try to find JSON object
	if idx := strings.Index(response, "{"); idx != -1 {
		// Find matching closing brace
		depth := 0
		for i := idx; i < len(response); i++ {
			switch response[i] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					return response[idx : i+1]
				}
			}
		}
	}

	// Try to find JSON array
	if idx := strings.Index(response, "["); idx != -1 {
		depth := 0
		for i := idx; i < len(response); i++ {
			switch response[i] {
			case '[':
				depth++
			case ']':
				depth--
				if depth == 0 {
					return response[idx : i+1]
				}
			}
		}
	}

	return response
}

// ValidateRequiredFields checks that specified fields in a map are non-empty
func ValidateRequiredFields(fields map[string]string) []string {
	var missing []string
	for name, value := range fields {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	return missing
}

// Now returns current timestamp in YYYY-MM-DD format
func Now() string {
	return time.Now().Format("2006-01-02")
}

// NowRFC3339 returns current timestamp in RFC3339 format
func NowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}

// NowWithTime returns current timestamp in YYYY-MM-DD HH:MM format
func NowWithTime() string {
	return time.Now().Format("2006-01-02 15:04")
}
