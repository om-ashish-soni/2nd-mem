package graph

import (
	"strings"
	"testing"
)

// mockProvider is a test double for providers.LLMProvider
type mockProvider struct {
	response string
	err      error
}

func (m *mockProvider) Complete(systemPrompt, userPrompt string) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	return m.response, nil
}

func TestExtractMetadata_Success(t *testing.T) {
	provider := &mockProvider{
		response: `{"title":"Cursor AI Editor Review","summary":"A detailed review of the Cursor AI code editor, comparing it to VSCode and examining its AI-powered features.","keywords":["cursor","vscode","ai","ide","code editor","autocomplete","chat","developer tools"],"tags":["engineering","tools","productivity"]}`,
	}

	meta, err := ExtractMetadata(provider, "Cursor is an AI-powered code editor...")
	if err != nil {
		t.Fatalf("ExtractMetadata() error: %v", err)
	}

	if meta.Title != "Cursor AI Editor Review" {
		t.Errorf("title = %q, want %q", meta.Title, "Cursor AI Editor Review")
	}
	if meta.Summary == "" {
		t.Error("summary is empty")
	}
	if len(meta.Keywords) == 0 {
		t.Error("keywords is empty")
	}
	if len(meta.Tags) == 0 {
		t.Error("tags is empty")
	}
}

func TestExtractMetadata_CodeFenceResponse(t *testing.T) {
	provider := &mockProvider{
		response: "```json\n{\"title\":\"Test Doc\",\"summary\":\"A test document.\",\"keywords\":[\"test\"],\"tags\":[\"misc\"]}\n```",
	}

	meta, err := ExtractMetadata(provider, "some content")
	if err != nil {
		t.Fatalf("ExtractMetadata() error: %v", err)
	}
	if meta.Title != "Test Doc" {
		t.Errorf("title = %q, want %q", meta.Title, "Test Doc")
	}
}

func TestExtractMetadata_ConversationalResponse(t *testing.T) {
	provider := &mockProvider{
		response: "Here is the metadata you requested:\n\n{\"title\":\"Test Doc\",\"summary\":\"A test document for parsing.\",\"keywords\":[\"test\",\"parsing\",\"json\"],\"tags\":[\"engineering\",\"testing\"]}",
	}

	meta, err := ExtractMetadata(provider, "some content")
	if err != nil {
		t.Fatalf("ExtractMetadata() error: %v", err)
	}
	if meta.Title != "Test Doc" {
		t.Errorf("title = %q, want %q", meta.Title, "Test Doc")
	}
}

func TestExtractMetadata_RetryOnMalformedJSON(t *testing.T) {
	// Use a custom provider that fails twice then succeeds
	customProvider := &retryMockProvider{
		responses: []string{
			"not json at all",
			"also not json",
			`{"title":"Finally Works","summary":"It worked on the third try.","keywords":["retry"],"tags":["test"]}`,
		},
	}

	meta, err := ExtractMetadata(customProvider, "content")
	if err != nil {
		t.Fatalf("ExtractMetadata() error after retries: %v", err)
	}
	if meta.Title != "Finally Works" {
		t.Errorf("title = %q, want %q", meta.Title, "Finally Works")
	}
}

func TestExtractMetadata_FailsAfterMaxRetries(t *testing.T) {
	provider := &retryMockProvider{
		responses: []string{
			"bad",
			"bad",
			"bad",
			"bad",
		},
	}

	_, err := ExtractMetadata(provider, "content")
	if err == nil {
		t.Fatal("expected error after max retries, got nil")
	}
}

func TestValidateMetadata_MissingFields(t *testing.T) {
	tests := []struct {
		name string
		meta *NodeMetadata
		want string
	}{
		{
			name: "missing title",
			meta: &NodeMetadata{Summary: "ok", Keywords: []string{"k"}, Tags: []string{"t"}},
			want: "title",
		},
		{
			name: "missing summary",
			meta: &NodeMetadata{Title: "ok", Keywords: []string{"k"}, Tags: []string{"t"}},
			want: "summary",
		},
		{
			name: "missing keywords",
			meta: &NodeMetadata{Title: "ok", Summary: "ok", Tags: []string{"t"}},
			want: "keywords",
		},
		{
			name: "missing tags",
			meta: &NodeMetadata{Title: "ok", Summary: "ok", Keywords: []string{"k"}},
			want: "tags",
		},
		{
			name: "title too long",
			meta: &NodeMetadata{Title: "this is a title that has way more than five words", Summary: "ok", Keywords: []string{"k"}, Tags: []string{"t"}},
			want: "exceeds 5 words",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMetadata(tt.meta)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want to contain %q", err.Error(), tt.want)
			}
		})
	}
}

func TestTruncateForMetadata(t *testing.T) {
	content := strings.Repeat("word ", 5000)
	truncated := truncateForMetadata(content, 4000)
	words := strings.Fields(truncated)
	if len(words) > 4002 {
		t.Errorf("truncated to %d words, want <= 4002", len(words))
	}
	if !strings.HasSuffix(truncated, "... (truncated)") {
		t.Error("truncated content should end with truncation marker")
	}

	short := "short content"
	result := truncateForMetadata(short, 4000)
	if result != short {
		t.Errorf("short content was modified: got %q, want %q", result, short)
	}
}

func TestKeywordsJSON(t *testing.T) {
	kw := []string{"cursor", "vscode", "ai"}
	json, err := KeywordsJSON(kw)
	if err != nil {
		t.Fatalf("KeywordsJSON() error: %v", err)
	}
	expected := `["cursor","vscode","ai"]`
	if json != expected {
		t.Errorf("KeywordsJSON() = %q, want %q", json, expected)
	}
}

func TestTagsJSON(t *testing.T) {
	tags := []string{"engineering", "tools"}
	json, err := TagsJSON(tags)
	if err != nil {
		t.Fatalf("TagsJSON() error: %v", err)
	}
	expected := `["engineering","tools"]`
	if json != expected {
		t.Errorf("TagsJSON() = %q, want %q", json, expected)
	}
}

// retryMockProvider returns responses in sequence for testing retry logic
type retryMockProvider struct {
	responses []string
	index     int
}

func (r *retryMockProvider) Complete(systemPrompt, userPrompt string) (string, error) {
	if r.index >= len(r.responses) {
		r.index = len(r.responses) - 1
	}
	resp := r.responses[r.index]
	r.index++
	return resp, nil
}
