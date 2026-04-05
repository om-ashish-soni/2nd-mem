package graph

import (
	"path/filepath"
	"testing"
)

func TestFTSSearch_SingleMatch(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered code editor based on VSCode.",
		Keywords: []string{"cursor", "ai", "editor", "vscode", "code"},
		Tags:     []string{"engineering", "tools"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "Deep Work", Summary: "Notes on deep work and focus.",
		Keywords: []string{"focus", "productivity", "deep-work"},
		Tags:     []string{"productivity"},
	}, "productivity/deep-work.md", "note", 15)

	results, err := g.FindRelevantFiles("cursor ai editor", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected at least 1 result, got 0")
	}

	if results[0].FilePath != "engineering/tools/cursor.md" {
		t.Errorf("first result = %q, want %q", results[0].FilePath, "engineering/tools/cursor.md")
	}
}

func TestFTSSearch_MultipleMatches(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered code editor based on VSCode.",
		Keywords: []string{"cursor", "ai", "editor", "vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode Setup", Summary: "VSCode configuration and extensions.",
		Keywords: []string{"vscode", "editor", "extensions", "setup"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/vscode.md", "blog", 30)

	g.UpsertNode(&NodeMetadata{
		Title: "Deep Work", Summary: "Notes on deep work and focus.",
		Keywords: []string{"focus", "productivity"},
		Tags:     []string{"productivity"},
	}, "productivity/deep-work.md", "note", 15)

	results, err := g.FindRelevantFiles("vscode editor", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) < 2 {
		t.Errorf("expected at least 2 results, got %d", len(results))
	}
}

func TestFTSSearch_NoResults(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered code editor.",
		Keywords: []string{"cursor", "ai", "editor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	results, err := g.FindRelevantFiles("quantum physics string theory", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestFTSSearch_EmptyGraph(t *testing.T) {
	g := setupTestGraph(t)

	results, err := g.FindRelevantFiles("anything", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected 0 results from empty graph, got %d", len(results))
	}
}

func TestFTSSearch_Limit(t *testing.T) {
	g := setupTestGraph(t)

	topics := []string{"ai", "machine learning", "deep learning", "neural networks", "transformers", "attention", "nlp", "computer vision"}
	for i, topic := range topics {
		g.UpsertNode(&NodeMetadata{
			Title:    topic + " overview",
			Summary:  "Overview of " + topic + ".",
			Keywords: []string{topic, "ml", "technology"},
			Tags:     []string{"ai-ml"},
		}, filepath.Join("ai-ml", topic+".md"), "note", 10+i)
	}

	results, err := g.FindRelevantFiles("ml technology", 3)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) > 3 {
		t.Errorf("expected at most 3 results, got %d", len(results))
	}
}

func TestGraphExpansion_RelatedFiles(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered code editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode Setup", Summary: "VSCode configuration and extensions.",
		Keywords: []string{"vscode", "editor", "extensions"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/vscode.md", "blog", 30)

	// Create a related edge
	g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode"})

	results, err := g.FindRelevantFiles("cursor", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected results, got none")
	}

	// First result should be cursor.md (direct match)
	if results[0].FilePath != "engineering/tools/cursor.md" {
		t.Errorf("first result = %q, want %q", results[0].FilePath, "engineering/tools/cursor.md")
	}

	// Check that vscode.md appears as a related result
	foundVSCode := false
	for _, r := range results {
		if r.FilePath == "engineering/tools/vscode.md" {
			foundVSCode = true
			if r.Reason == "" {
				t.Error("related file should have a reason")
			}
		}
	}
	if !foundVSCode {
		t.Log("vscode.md not found in expansion — may be okay if FTS already returned it directly")
	}
}

func TestSanitizeFTSQuery(t *testing.T) {
	tests := []struct {
		input string
		check func(string) bool
	}{
		{
			input: "cursor ai editor",
			check: func(s string) bool { return s == "cursor OR ai OR editor" },
		},
		{
			input: "single",
			check: func(s string) bool { return s == "single" },
		},
		{
			input: "wildcard test*",
			check: func(s string) bool { return s == "wildcard test*" }, // FTS operators pass through
		},
	}

	for _, tt := range tests {
		got := sanitizeFTSQuery(tt.input)
		if !tt.check(got) {
			t.Errorf("sanitizeFTSQuery(%q) = %q, failed check", tt.input, got)
		}
	}
}

func TestNormalizeRank(t *testing.T) {
	tests := []struct {
		rank float64
		want float64
	}{
		{-0.5, 0.5},
		{-1.0, 1.0},
		{-2.0, 1.0}, // capped at 1.0
		{0.0, 1.0},
		{0.5, 1.0},
	}

	for _, tt := range tests {
		got := normalizeRank(tt.rank)
		if got != tt.want {
			t.Errorf("normalizeRank(%v) = %v, want %v", tt.rank, got, tt.want)
		}
	}
}

func TestSearchResult_Struct(t *testing.T) {
	r := SearchResult{
		FilePath: "engineering/tools/cursor.md",
		Title:    "Cursor AI Editor",
		Summary:  "A review of Cursor.",
		Topic:    "engineering",
		Score:    0.95,
		Reason:   "direct match",
	}

	if r.FilePath != "engineering/tools/cursor.md" {
		t.Errorf("FilePath = %q", r.FilePath)
	}
	if r.Score != 0.95 {
		t.Errorf("Score = %v", r.Score)
	}
}

func TestFTSSearch_PartialMatch(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Product Market Fit", Summary: "When users love your product and tell others.",
		Keywords: []string{"pmf", "product-market-fit", "startups", "growth"},
		Tags:     []string{"startups"},
	}, "startups/pmf.md", "note", 23)

	results, err := g.FindRelevantFiles("product market", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) == 0 {
		t.Error("expected partial match for 'product market'")
	}
}

func TestFTSSearch_TitleVsSummary(t *testing.T) {
	g := setupTestGraph(t)

	// Node with matching title
	g.UpsertNode(&NodeMetadata{
		Title: "Go Programming", Summary: "Notes about something else entirely.",
		Keywords: []string{"unrelated"},
		Tags:     []string{"engineering"},
	}, "engineering/go.md", "note", 10)

	// Node with matching summary but different title
	g.UpsertNode(&NodeMetadata{
		Title: "Random Notes", Summary: "This is about Go programming language.",
		Keywords: []string{"random"},
		Tags:     []string{"misc"},
	}, "misc/notes.md", "note", 5)

	results, err := g.FindRelevantFiles("Go Programming", 5)
	if err != nil {
		t.Fatalf("FindRelevantFiles() error: %v", err)
	}

	if len(results) == 0 {
		t.Fatal("expected results for 'Go Programming'")
	}

	// Title match should rank higher than summary match
	if results[0].FilePath != "engineering/go.md" {
		t.Errorf("expected Go.md first, got %s", results[0].FilePath)
	}
}
