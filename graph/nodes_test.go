package graph

import (
	"fmt"
	"path/filepath"
	"testing"
)

func setupTestGraph(t *testing.T) *Graph {
	t.Helper()
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	t.Cleanup(func() { g.Close() })
	return g
}

func TestUpsertNode_InsertAndSyncFTS(t *testing.T) {
	g := setupTestGraph(t)

	meta := &NodeMetadata{
		Title:    "Cursor AI Editor",
		Summary:  "A review of Cursor AI editor.",
		Keywords: []string{"cursor", "ai", "ide", "vscode"},
		Tags:     []string{"engineering", "tools"},
	}

	err := g.UpsertNode(meta, "engineering/tools/cursor.md", "blog", 42)
	if err != nil {
		t.Fatalf("UpsertNode() error: %v", err)
	}

	node, err := g.GetNode("engineering/tools/cursor.md")
	if err != nil {
		t.Fatalf("GetNode() error: %v", err)
	}
	if node.Title != "Cursor AI Editor" {
		t.Errorf("title = %q, want %q", node.Title, "Cursor AI Editor")
	}
	if node.LineCount != 42 {
		t.Errorf("lineCount = %d, want 42", node.LineCount)
	}
	if node.SourceType != "blog" {
		t.Errorf("sourceType = %q, want %q", node.SourceType, "blog")
	}

	var ftsCount int
	g.db.QueryRow("SELECT COUNT(*) FROM nodes_fts WHERE id = ?", "engineering/tools/cursor.md").Scan(&ftsCount)
	if ftsCount != 1 {
		t.Error("FTS entry not created")
	}
}

func TestUpsertNode_UpdateExisting(t *testing.T) {
	g := setupTestGraph(t)

	meta1 := &NodeMetadata{
		Title:    "Old Title",
		Summary:  "Old summary.",
		Keywords: []string{"old"},
		Tags:     []string{"test"},
	}
	if err := g.UpsertNode(meta1, "test.md", "note", 10); err != nil {
		t.Fatalf("first UpsertNode() error: %v", err)
	}

	meta2 := &NodeMetadata{
		Title:    "New Title",
		Summary:  "New summary.",
		Keywords: []string{"new", "updated"},
		Tags:     []string{"test", "updated"},
	}
	if err := g.UpsertNode(meta2, "test.md", "note", 20); err != nil {
		t.Fatalf("second UpsertNode() error: %v", err)
	}

	node, err := g.GetNode("test.md")
	if err != nil {
		t.Fatalf("GetNode() error: %v", err)
	}
	if node.Title != "New Title" {
		t.Errorf("title = %q, want %q", node.Title, "New Title")
	}
	if node.LineCount != 20 {
		t.Errorf("lineCount = %d, want 20", node.LineCount)
	}
}

func TestDetectAndCreateEdges(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode Review", Summary: "VSCode is a popular editor.",
		Keywords: []string{"vscode", "editor", "microsoft", "extensions"},
		Tags:     []string{"engineering", "tools"},
	}, "engineering/tools/vscode.md", "blog", 30)

	g.UpsertNode(&NodeMetadata{
		Title: "Deep Work", Summary: "Notes on deep work practices.",
		Keywords: []string{"focus", "productivity", "deep-work"},
		Tags:     []string{"productivity"},
	}, "productivity/deep-work.md", "note", 15)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode", "ide"},
		Tags:     []string{"engineering", "tools"},
	}, "engineering/tools/cursor.md", "blog", 42)

	err := g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode", "ide"})
	if err != nil {
		t.Fatalf("DetectAndCreateEdges() error: %v", err)
	}

	var edgeCount int
	g.db.QueryRow(`SELECT COUNT(*) FROM edges WHERE source_id = ? AND edge_type = 'related'`,
		"engineering/tools/cursor.md").Scan(&edgeCount)
	if edgeCount == 0 {
		t.Error("no related edges created")
	}

	var vscodeEdge float64
	g.db.QueryRow(`SELECT weight FROM edges WHERE source_id = ? AND target_id = ?`,
		"engineering/tools/cursor.md", "engineering/tools/vscode.md").Scan(&vscodeEdge)
	if vscodeEdge == 0 {
		t.Error("no edge to vscode.md")
	}
}

func TestDetectAndCreateEdges_LowWeightSkipped(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Unrelated Topic", Summary: "Something completely different.",
		Keywords: []string{"gardening", "plants", "soil"},
		Tags:     []string{"hobby"},
	}, "hobby/gardening.md", "note", 10)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor AI Editor", Summary: "Cursor is an AI-powered editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode", "ide"},
		Tags:     []string{"engineering", "tools"},
	}, "engineering/tools/cursor.md", "blog", 42)

	err := g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode", "ide"})
	if err != nil {
		t.Fatalf("DetectAndCreateEdges() error: %v", err)
	}

	var edgeCount int
	g.db.QueryRow(`SELECT COUNT(*) FROM edges WHERE source_id = ? AND target_id = ?`,
		"engineering/tools/cursor.md", "hobby/gardening.md").Scan(&edgeCount)
	if edgeCount > 0 {
		t.Error("low-weight edge should not be created")
	}
}

func TestEnsureDirectory(t *testing.T) {
	g := setupTestGraph(t)

	err := g.EnsureDirectory("engineering/tools")
	if err != nil {
		t.Fatalf("EnsureDirectory() error: %v", err)
	}

	var name string
	g.db.QueryRow(`SELECT name FROM directories WHERE id = ?`, "engineering/tools").Scan(&name)
	if name != "tools" {
		t.Errorf("name = %q, want %q", name, "tools")
	}
}

func TestCreateParentEdge(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.EnsureDirectory("engineering/tools")

	err := g.CreateParentEdge("engineering/tools/cursor.md", "engineering/tools")
	if err != nil {
		t.Fatalf("CreateParentEdge() error: %v", err)
	}

	var edgeType string
	g.db.QueryRow(`SELECT edge_type FROM edges WHERE source_id = ? AND target_id = ?`,
		"engineering/tools/cursor.md", "engineering/tools").Scan(&edgeType)
	if edgeType != "parent" {
		t.Errorf("edge_type = %q, want %q", edgeType, "parent")
	}
}

func TestBubbleUpDirectoryUpdate(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode", Summary: "Popular editor.",
		Keywords: []string{"vscode", "editor", "microsoft"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/vscode.md", "blog", 30)

	err := g.BubbleUpDirectoryUpdate("engineering/tools/cursor.md")
	if err != nil {
		t.Fatalf("BubbleUpDirectoryUpdate() error: %v", err)
	}

	var fileCount int
	g.db.QueryRow(`SELECT file_count FROM directories WHERE id = ?`, "engineering/tools").Scan(&fileCount)
	if fileCount < 1 {
		t.Errorf("engineering/tools file_count = %d, want >= 1", fileCount)
	}

	g.db.QueryRow(`SELECT file_count FROM directories WHERE id = ?`, "engineering").Scan(&fileCount)
	if fileCount < 1 {
		t.Errorf("engineering file_count = %d, want >= 1", fileCount)
	}

	g.db.QueryRow(`SELECT file_count FROM directories WHERE id = ?`, "").Scan(&fileCount)
	if fileCount < 1 {
		t.Errorf("root file_count = %d, want >= 1", fileCount)
	}
}

func TestGetAncestors(t *testing.T) {
	tests := []struct {
		path string
		want []string
	}{
		{"engineering/tools/cursor.md", []string{"engineering/tools", "engineering", ""}},
		{"startups/pmf.md", []string{"startups", ""}},
		{"root.md", []string{""}},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got := getAncestors(tt.path)
			if len(got) != len(tt.want) {
				t.Errorf("getAncestors(%q) = %v, want %v", tt.path, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("getAncestors(%q)[%d] = %q, want %q", tt.path, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestTopicFromPath(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"engineering/tools/cursor.md", "engineering"},
		{"startups/pmf.md", "startups"},
		{"ai-ml/transformers.md", "ai-ml"},
		{"root.md", "root.md"},
	}

	for _, tt := range tests {
		got := topicFromPath(tt.path)
		if got != tt.want {
			t.Errorf("topicFromPath(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestDeleteNode(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	err := g.DeleteNode("engineering/tools/cursor.md")
	if err != nil {
		t.Fatalf("DeleteNode() error: %v", err)
	}

	_, err = g.GetNode("engineering/tools/cursor.md")
	if err == nil {
		t.Error("expected error after deletion, got nil")
	}

	var ftsCount int
	g.db.QueryRow("SELECT COUNT(*) FROM nodes_fts WHERE id = ?", "engineering/tools/cursor.md").Scan(&ftsCount)
	if ftsCount != 0 {
		t.Error("FTS entry not deleted")
	}

	var edgeCount int
	g.db.QueryRow("SELECT COUNT(*) FROM edges WHERE source_id = ? OR target_id = ?",
		"engineering/tools/cursor.md", "engineering/tools/cursor.md").Scan(&edgeCount)
	if edgeCount != 0 {
		t.Error("edges not deleted")
	}
}

func TestFullIngestFlow(t *testing.T) {
	g := setupTestGraph(t)

	meta := &NodeMetadata{
		Title:    "Cursor AI Editor Review",
		Summary:  "A detailed review of Cursor AI code editor and its features.",
		Keywords: []string{"cursor", "ai", "ide", "vscode", "editor", "code", "developer"},
		Tags:     []string{"engineering", "tools", "productivity"},
	}
	filePath := "engineering/tools/cursor.md"

	if err := g.UpsertNode(meta, filePath, "blog", 50); err != nil {
		t.Fatalf("UpsertNode() error: %v", err)
	}

	dirPath := "engineering/tools"
	if err := g.EnsureDirectory(dirPath); err != nil {
		t.Fatalf("EnsureDirectory() error: %v", err)
	}

	if err := g.CreateParentEdge(filePath, dirPath); err != nil {
		t.Fatalf("CreateParentEdge() error: %v", err)
	}

	if err := g.BubbleUpDirectoryUpdate(filePath); err != nil {
		t.Fatalf("BubbleUpDirectoryUpdate() error: %v", err)
	}

	node, err := g.GetNode(filePath)
	if err != nil {
		t.Fatalf("GetNode() error: %v", err)
	}
	if node.Title != "Cursor AI Editor Review" {
		t.Errorf("title = %q, want %q", node.Title, "Cursor AI Editor Review")
	}

	var parentEdge string
	g.db.QueryRow(`SELECT edge_type FROM edges WHERE source_id = ? AND target_id = ?`,
		filePath, dirPath).Scan(&parentEdge)
	if parentEdge != "parent" {
		t.Errorf("parent edge_type = %q, want %q", parentEdge, "parent")
	}

	var dirFileCount int
	g.db.QueryRow(`SELECT file_count FROM directories WHERE id = ?`, dirPath).Scan(&dirFileCount)
	if dirFileCount != 1 {
		t.Errorf("dir file_count = %d, want 1", dirFileCount)
	}
}

func TestGetNode_NotFound(t *testing.T) {
	g := setupTestGraph(t)

	_, err := g.GetNode("nonexistent.md")
	if err == nil {
		t.Error("expected error for nonexistent node, got nil")
	}
}

func TestUpsertNode_EmptyKeywords(t *testing.T) {
	g := setupTestGraph(t)

	meta := &NodeMetadata{
		Title:    "Minimal Node",
		Summary:  "A node with no keywords.",
		Keywords: []string{},
		Tags:     []string{"test"},
	}

	err := g.UpsertNode(meta, "test/minimal.md", "note", 5)
	if err != nil {
		t.Fatalf("UpsertNode() with empty keywords error: %v", err)
	}

	err = g.DetectAndCreateEdges("test/minimal.md", []string{})
	if err != nil {
		t.Fatalf("DetectAndCreateEdges() with empty keywords error: %v", err)
	}
}

func TestBubbleUpDirectoryUpdate_NestedDirs(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.BubbleUpDirectoryUpdate("engineering/tools/cursor.md")

	ids := []string{"engineering/tools", "engineering", ""}
	for _, id := range ids {
		var updatedAt string
		err := g.db.QueryRow(`SELECT updated_at FROM directories WHERE id = ?`, id).Scan(&updatedAt)
		if err != nil {
			t.Errorf("directory %q not found: %v", id, err)
		}
		if updatedAt == "" {
			t.Errorf("directory %q has no updated_at", id)
		}
	}
}

func TestDetectAndCreateEdges_Idempotent(t *testing.T) {
	g := setupTestGraph(t)

	g.UpsertNode(&NodeMetadata{
		Title: "VSCode", Summary: "Popular editor.",
		Keywords: []string{"vscode", "editor"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/vscode.md", "blog", 30)

	g.UpsertNode(&NodeMetadata{
		Title: "Cursor", Summary: "AI editor.",
		Keywords: []string{"cursor", "ai", "editor", "vscode"},
		Tags:     []string{"engineering"},
	}, "engineering/tools/cursor.md", "blog", 42)

	g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode"})
	g.DetectAndCreateEdges("engineering/tools/cursor.md", []string{"cursor", "ai", "editor", "vscode"})

	var edgeCount int
	g.db.QueryRow(`SELECT COUNT(*) FROM edges WHERE source_id = ? AND target_id = ?`,
		"engineering/tools/cursor.md", "engineering/tools/vscode.md").Scan(&edgeCount)
	if edgeCount != 1 {
		t.Errorf("edge count = %d, want 1 (idempotent)", edgeCount)
	}
}

func TestUpsertNode_LargeContent(t *testing.T) {
	g := setupTestGraph(t)

	meta := &NodeMetadata{
		Title:    "Large Document",
		Summary:  "A very large document with lots of content.",
		Keywords: []string{"large", "document", "content"},
		Tags:     []string{"test"},
	}

	err := g.UpsertNode(meta, "test/large.md", "note", 2000)
	if err != nil {
		t.Fatalf("UpsertNode() with large content error: %v", err)
	}

	node, err := g.GetNode("test/large.md")
	if err != nil {
		t.Fatalf("GetNode() error: %v", err)
	}
	if node.LineCount != 2000 {
		t.Errorf("lineCount = %d, want 2000", node.LineCount)
	}
}

func TestGraph_ConcurrentAccess(t *testing.T) {
	g := setupTestGraph(t)

	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func(n int) {
			path := filepath.Join("concurrent", fmt.Sprintf("test-%d.md", n))
			meta := &NodeMetadata{
				Title:    "Concurrent Test",
				Summary:  "Testing concurrent access.",
				Keywords: []string{"concurrent", "test"},
				Tags:     []string{"test"},
			}
			done <- g.UpsertNode(meta, path, "note", 10)
		}(i)
	}

	for i := 0; i < 10; i++ {
		if err := <-done; err != nil {
			t.Errorf("concurrent UpsertNode error: %v", err)
		}
	}

	var count int
	g.db.QueryRow("SELECT COUNT(*) FROM nodes WHERE topic = 'concurrent'").Scan(&count)
	if count != 10 {
		t.Errorf("concurrent node count = %d, want 10", count)
	}
}

func TestEnsureDirectory_RootDirectory(t *testing.T) {
	g := setupTestGraph(t)

	err := g.EnsureDirectory("")
	if err != nil {
		t.Fatalf("EnsureDirectory(\"\") error: %v", err)
	}

	var name string
	g.db.QueryRow(`SELECT name FROM directories WHERE id = ?`, "").Scan(&name)
	if name != "root" {
		t.Errorf("root directory name = %q, want %q", name, "root")
	}
}

func TestDeleteNode_NonExistent(t *testing.T) {
	g := setupTestGraph(t)

	err := g.DeleteNode("nonexistent.md")
	if err != nil {
		t.Fatalf("DeleteNode() on nonexistent file should not error: %v", err)
	}
}

func TestUpsertNode_SpecialCharacters(t *testing.T) {
	g := setupTestGraph(t)

	meta := &NodeMetadata{
		Title:    "C++ and Go: A Comparison",
		Summary:  "Comparing C++ and Go for systems programming.",
		Keywords: []string{"c++", "go", "systems", "programming", "performance"},
		Tags:     []string{"engineering", "languages"},
	}

	err := g.UpsertNode(meta, "engineering/languages/cpp-vs-go.md", "blog", 100)
	if err != nil {
		t.Fatalf("UpsertNode() with special characters error: %v", err)
	}

	node, err := g.GetNode("engineering/languages/cpp-vs-go.md")
	if err != nil {
		t.Fatalf("GetNode() error: %v", err)
	}
	if node.Title != "C++ and Go: A Comparison" {
		t.Errorf("title = %q, want %q", node.Title, "C++ and Go: A Comparison")
	}
}
