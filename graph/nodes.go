package graph

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// UpsertNode inserts or updates a node in the graph and syncs the FTS index
func (g *Graph) UpsertNode(meta *NodeMetadata, filePath string, sourceType string, lineCount int) error {
	topic := topicFromPath(filePath)
	keywordsJSON, _ := KeywordsJSON(meta.Keywords)
	tagsJSON, _ := TagsJSON(meta.Tags)

	_, err := g.db.Exec(`
		INSERT INTO nodes (id, title, node_type, topic, summary, keywords, tags, source_type, line_count, updated_at)
		VALUES (?, ?, 'file', ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			title      = excluded.title,
			summary    = excluded.summary,
			keywords   = excluded.keywords,
			tags       = excluded.tags,
			source_type = excluded.source_type,
			line_count = excluded.line_count,
			updated_at = CURRENT_TIMESTAMP
	`, filePath, meta.Title, topic, meta.Summary, keywordsJSON, tagsJSON, sourceType, lineCount)
	if err != nil {
		return fmt.Errorf("upsert node %s: %w", filePath, err)
	}

	// Sync FTS index
	if err := g.syncFTS(filePath, meta); err != nil {
		return fmt.Errorf("sync FTS for %s: %w", filePath, err)
	}

	return nil
}

// syncFTS updates the FTS virtual table to match the nodes table
func (g *Graph) syncFTS(filePath string, meta *NodeMetadata) error {
	keywordsJSON, err := KeywordsJSON(meta.Keywords)
	if err != nil {
		return fmt.Errorf("keywords JSON encoding: %w", err)
	}

	// Delete old FTS entry if exists (ignore errors for non-existent entries)
	g.db.Exec(`DELETE FROM nodes_fts WHERE id = ?`, filePath)

	// Insert new FTS entry
	_, err = g.db.Exec(`
		INSERT INTO nodes_fts (id, title, summary, keywords)
		VALUES (?, ?, ?, ?)
	`, filePath, meta.Title, meta.Summary, keywordsJSON)
	if err != nil {
		return fmt.Errorf("insert FTS entry for %s: %w", filePath, err)
	}
	return nil
}

// DetectAndCreateEdges finds existing nodes that share keywords with the new node and creates 'related' edges
func (g *Graph) DetectAndCreateEdges(sourceID string, keywords []string) error {
	if len(keywords) == 0 {
		return nil
	}

	type match struct {
		targetID string
		score    int
	}

	matches := make(map[string]int)

	for _, kw := range keywords {
		rows, err := g.db.Query(`
			SELECT id FROM nodes
			WHERE id != ?
			AND (
				keywords LIKE ? OR
				title LIKE ? OR
				summary LIKE ?
			)
		`, sourceID, "%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
		if err != nil {
			return fmt.Errorf("query keyword matches for %q: %w", kw, err)
		}

		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("scan match: %w", err)
			}
			matches[id]++
		}
		rows.Close()
	}

	// Create edges for matches with sufficient overlap
	for targetID, sharedCount := range matches {
		weight := float64(sharedCount) / float64(len(keywords))
		if weight < 0.3 {
			continue
		}

		_, err := g.db.Exec(`
			INSERT OR IGNORE INTO edges (source_id, target_id, edge_type, weight)
			VALUES (?, ?, 'related', ?)
		`, sourceID, targetID, weight)
		if err != nil {
			return fmt.Errorf("create edge %s -> %s: %w", sourceID, targetID, err)
		}
	}

	return nil
}

// CreateParentEdge creates a 'parent' edge from a file to its directory node
func (g *Graph) CreateParentEdge(filePath string, dirPath string) error {
	// Ensure the directory node exists in the nodes table as well (for FK constraint)
	if err := g.ensureDirectoryNode(dirPath); err != nil {
		return err
	}

	_, err := g.db.Exec(`
		INSERT OR IGNORE INTO edges (source_id, target_id, edge_type, weight)
		VALUES (?, ?, 'parent', 1.0)
	`, filePath, dirPath)
	return err
}

// ensureDirectoryNode creates a directory entry in the nodes table (separate from directories table)
// so that foreign key constraints on edges are satisfied
func (g *Graph) ensureDirectoryNode(dirPath string) error {
	name := filepath.Base(dirPath)
	if dirPath == "" {
		name = "root"
	}

	_, err := g.db.Exec(`
		INSERT OR IGNORE INTO nodes (id, title, node_type, topic, updated_at)
		VALUES (?, ?, 'directory', ?, CURRENT_TIMESTAMP)
	`, dirPath, name+" directory", topicFromPath(dirPath))
	return err
}

// EnsureDirectory ensures a directory node exists and returns its path
func (g *Graph) EnsureDirectory(dirPath string) error {
	name := filepath.Base(dirPath)
	if dirPath == "" {
		name = "root"
	}

	parentID := ""
	if dirPath != "" {
		parentID = filepath.Dir(dirPath)
		if parentID == "." {
			parentID = ""
		}
	}

	_, err := g.db.Exec(`
		INSERT OR IGNORE INTO directories (id, parent_id, name, updated_at)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(id) DO UPDATE SET
			name       = excluded.name,
			parent_id  = excluded.parent_id,
			updated_at = CURRENT_TIMESTAMP
	`, dirPath, parentID, name)
	return err
}

// BubbleUpDirectoryUpdate updates all ancestor directory nodes with aggregated stats
func (g *Graph) BubbleUpDirectoryUpdate(filePath string) error {
	ancestors := getAncestors(filePath)

	for _, dirPath := range ancestors {
		if err := g.EnsureDirectory(dirPath); err != nil {
			return fmt.Errorf("ensure directory %s: %w", dirPath, err)
		}

		pattern := dirPath + "/%"
		if dirPath == "" {
			pattern = "%"
		}

		_, err := g.db.Exec(`
			UPDATE directories
			SET
				file_count   = (SELECT COUNT(*) FROM nodes WHERE id LIKE ? AND node_type = 'file'),
				key_concepts = (
					SELECT JSON_GROUP_ARRAY(DISTINCT value)
					FROM (
						SELECT value FROM nodes, JSON_EACH(nodes.keywords)
						WHERE nodes.id LIKE ? AND nodes.node_type = 'file'
						LIMIT 50
					)
				),
				updated_at   = CURRENT_TIMESTAMP
			WHERE id = ?
		`, pattern, pattern, dirPath)
		if err != nil {
			return fmt.Errorf("update directory %s: %w", dirPath, err)
		}
	}

	return nil
}

// GetAncestors returns all ancestor directory paths for a file path
// e.g. "engineering/tools/cursor.md" → ["engineering/tools", "engineering", ""]
func getAncestors(filePath string) []string {
	dir := filepath.Dir(filePath)
	if dir == "." {
		return []string{""}
	}

	ancestors := []string{dir}
	for {
		parent := filepath.Dir(dir)
		if parent == "." || parent == dir {
			break
		}
		ancestors = append(ancestors, parent)
		dir = parent
	}
	ancestors = append(ancestors, "")
	return ancestors
}

// topicFromPath extracts the top-level topic from a file path
func topicFromPath(filePath string) string {
	parts := strings.Split(filepath.ToSlash(filePath), "/")
	if len(parts) > 0 && parts[0] != "" {
		return parts[0]
	}
	return ""
}

// DeleteNode removes a node and its FTS entry from the graph
func (g *Graph) DeleteNode(filePath string) error {
	tx, err := g.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM nodes_fts WHERE id = ?`, filePath); err != nil {
		return fmt.Errorf("delete FTS entry: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM edges WHERE source_id = ? OR target_id = ?`, filePath, filePath); err != nil {
		return fmt.Errorf("delete edges: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM nodes WHERE id = ?`, filePath); err != nil {
		return fmt.Errorf("delete node: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// GetNode retrieves a node by its file path ID
func (g *Graph) GetNode(filePath string) (*Node, error) {
	var n Node
	var keywordsJSON, tagsJSON sql.NullString

	err := g.db.QueryRow(`
		SELECT id, title, node_type, topic, summary, keywords, tags, source_type, line_count, created_at, updated_at
		FROM nodes WHERE id = ?
	`, filePath).Scan(
		&n.ID, &n.Title, &n.NodeType, &n.Topic, &n.Summary,
		&keywordsJSON, &tagsJSON, &n.SourceType, &n.LineCount,
		&n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get node %s: %w", filePath, err)
	}

	if keywordsJSON.Valid {
		json.Unmarshal([]byte(keywordsJSON.String), &n.Keywords)
	}
	if tagsJSON.Valid {
		json.Unmarshal([]byte(tagsJSON.String), &n.Tags)
	}

	return &n, nil
}

// Node represents a knowledge file node from the graph
type Node struct {
	ID         string
	Title      string
	NodeType   string
	Topic      string
	Summary    string
	Keywords   []string
	Tags       []string
	SourceType string
	LineCount  int
	CreatedAt  string
	UpdatedAt  string
}
