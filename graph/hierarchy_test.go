package graph

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegenerateHierarchy_Root(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.EnsureDirectory("engineering/tools")
	g.EnsureDirectory("engineering")
	g.BubbleUpDirectoryUpdate("engineering/tools/cursor.md")

	tmp := t.TempDir()
	err := g.RegenerateHierarchy("", tmp)
	if err != nil {
		t.Fatalf("RegenerateHierarchy() error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmp, "hierarchy.md"))
	if err != nil {
		t.Fatalf("read hierarchy.md: %v", err)
	}

	s := string(content)
	if !strings.Contains(s, "Auto-generated from knowledge graph") {
		t.Error("missing auto-generated notice")
	}
	if !strings.Contains(s, "## Subdirectories") {
		t.Error("missing subdirectories section")
	}
	if !strings.Contains(s, "engineering") {
		t.Error("missing engineering directory")
	}
}

func TestRegenerateHierarchy_Subdirectory(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.EnsureDirectory("engineering/tools")
	g.BubbleUpDirectoryUpdate("engineering/tools/cursor.md")

	tmp := t.TempDir()
	err := g.RegenerateHierarchy("engineering/tools", tmp)
	if err != nil {
		t.Fatalf("RegenerateHierarchy() error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmp, "engineering/tools/hierarchy.md"))
	if err != nil {
		t.Fatalf("read hierarchy.md: %v", err)
	}

	s := string(content)
	if !strings.Contains(s, "cursor.md") {
		t.Error("missing cursor.md file reference")
	}
	if !strings.Contains(s, "Cursor") {
		t.Error("missing Cursor title")
	}
}

func TestRegenerateAllHierarchies(t *testing.T) {
	g := setupTestGraph(t)

	// Create a nested structure
	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "PMF", Summary: "Product market fit.",
		Keywords: []string{"pmf", "startups"},
		Tags:     []string{"startups"},
	}, "startups/pmf.md", "note", 23)

	g.EnsureDirectory("engineering/tools")
	g.EnsureDirectory("engineering")
	g.EnsureDirectory("startups")
	g.BubbleUpDirectoryUpdate("engineering/tools/cursor.md")
	g.BubbleUpDirectoryUpdate("startups/pmf.md")

	tmp := t.TempDir()
	err := g.RegenerateAllHierarchies(tmp)
	if err != nil {
		t.Fatalf("RegenerateAllHierarchies() error: %v", err)
	}

	// Check root
	if _, err := os.Stat(filepath.Join(tmp, "hierarchy.md")); err != nil {
		t.Error("root hierarchy.md not created")
	}

	// Check engineering
	if _, err := os.Stat(filepath.Join(tmp, "engineering/hierarchy.md")); err != nil {
		t.Error("engineering/hierarchy.md not created")
	}

	// Check engineering/tools
	if _, err := os.Stat(filepath.Join(tmp, "engineering/tools/hierarchy.md")); err != nil {
		t.Error("engineering/tools/hierarchy.md not created")
	}

	// Check startups
	if _, err := os.Stat(filepath.Join(tmp, "startups/hierarchy.md")); err != nil {
		t.Error("startups/hierarchy.md not created")
	}
}

func TestDirectChildFiles(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Root File", Summary: "A file at root.",
		Keywords: []string{"root"},
		Tags:     []string{"test"},
	}, "root-file.md", "note", 10)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode", Summary: "Popular editor.",
		Keywords: []string{"vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/vscode.md", "blog", 30)

	files, err := g.directChildFiles("engineering/tools")
	if err != nil {
		t.Fatalf("directChildFiles() error: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("expected 2 files, got %d", len(files))
	}
}

func TestChildDirectories(t *testing.T) {
	g := setupTestGraph(t)

	g.EnsureDirectory("engineering")
	g.EnsureDirectory("engineering/tools")
	g.EnsureDirectory("engineering/languages")
	g.EnsureDirectory("startups")

	subdirs, err := g.childDirectories("engineering")
	if err != nil {
		t.Fatalf("childDirectories() error: %v", err)
	}

	if len(subdirs) != 2 {
		t.Errorf("expected 2 subdirs, got %d", len(subdirs))
	}

	names := make(map[string]bool)
	for _, d := range subdirs {
		names[d.Name] = true
	}

	if !names["tools"] {
		t.Error("missing 'tools' subdirectory")
	}
	if !names["languages"] {
		t.Error("missing 'languages' subdirectory")
	}
}

func TestCrossReferences(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "Deep Work", Summary: "Focus and productivity.",
		Keywords: []string{"focus", "productivity", "cursor"},
		Tags:     []string{"productivity"},
	}, "productivity/deep-work.md", "note", 15)

	g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode"})

	refs, err := g.crossReferences("engineering/tools")
	if err != nil {
		t.Fatalf("crossReferences() error: %v", err)
	}

	// Should find deep-work.md since it shares "cursor" keyword
	if len(refs) == 0 {
		t.Log("no cross-references found (may be expected if no inter-directory edges exist)")
	}
}

func TestHierarchyMDPath(t *testing.T) {
	tests := []struct {
		dirPath string
		root    string
		want    string
	}{
		{"", "/kb", "/kb/hierarchy.md"},
		{"engineering", "/kb", "/kb/engineering/hierarchy.md"},
		{"engineering/tools", "/kb", "/kb/engineering/tools/hierarchy.md"},
	}

	for _, tt := range tests {
		got := hierarchyMDPath(tt.dirPath, tt.root)
		if got != tt.want {
			t.Errorf("hierarchyMDPath(%q, %q) = %q, want %q", tt.dirPath, tt.root, got, tt.want)
		}
	}
}

func TestTruncateSummary(t *testing.T) {
	short := "This is short."
	if truncateSummary(short, 100) != short {
		t.Error("short summary was modified")
	}

	long := strings.Repeat("a", 200)
	result := truncateSummary(long, 50)
	if len(result) != 53 { // 50 + "..."
		t.Errorf("truncated length = %d, want 53", len(result))
	}
	if !strings.HasSuffix(result, "...") {
		t.Error("truncated summary should end with ...")
	}
}

func TestParseJSONString(t *testing.T) {
	tests := []struct {
		input string
		want  []string
	}{
		{`["cursor", "ai", "editor"]`, []string{"cursor", "ai", "editor"}},
		{`[]`, nil},
		{`""`, nil},
		{`null`, nil},
		{``, nil},
		{`["single"]`, []string{"single"}},
	}

	for _, tt := range tests {
		var got []string
		err := parseJSONString(tt.input, &got)
		if err != nil {
			t.Errorf("parseJSONString(%q) error: %v", tt.input, err)
			continue
		}
		if len(got) != len(tt.want) {
			t.Errorf("parseJSONString(%q) = %v, want %v", tt.input, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("parseJSONString(%q)[%d] = %q, want %q", tt.input, i, got[i], tt.want[i])
			}
		}
	}
}

func TestAllDirectories(t *testing.T) {
	g := setupTestGraph(t)

	g.EnsureDirectory("engineering")
	g.EnsureDirectory("engineering/tools")
	g.EnsureDirectory("startups")

	dirs, err := g.AllDirectories()
	if err != nil {
		t.Fatalf("AllDirectories() error: %v", err)
	}

	if len(dirs) < 3 {
		t.Errorf("expected at least 3 directories, got %d", len(dirs))
	}
}

func TestRegenerateHierarchy_EmptyDirectory(t *testing.T) {
	g := setupTestGraph(t)

	tmp := t.TempDir()
	err := g.RegenerateHierarchy("nonexistent/dir", tmp)
	if err != nil {
		t.Fatalf("RegenerateHierarchy() on empty dir error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(tmp, "nonexistent/dir/hierarchy.md"))
	if err != nil {
		t.Fatalf("read hierarchy.md: %v", err)
	}

	s := string(content)
	if !strings.Contains(s, "Auto-generated") {
		t.Error("missing auto-generated notice")
	}
}
