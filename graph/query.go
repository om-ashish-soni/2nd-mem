package graph

import (
	"database/sql"
	"fmt"
	"strings"
)

// SearchResult holds a file found by the graph query engine
type SearchResult struct {
	FilePath string
	Title    string
	Summary  string
	Topic    string
	Score    float64
	Reason   string // "direct match" | "related to X"
}

// FindRelevantFiles uses SQLite FTS and graph expansion to find relevant .md files
func (g *Graph) FindRelevantFiles(query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 5
	}

	// Step 1: FTS search — fast full-text match
	ftsResults, err := g.ftsSearch(query, limit)
	if err != nil {
		return nil, fmt.Errorf("FTS search: %w", err)
	}

	if len(ftsResults) == 0 {
		return nil, nil
	}

	// Step 2: Graph expansion — follow edges from top matches
	expanded, err := g.expandGraph(ftsResults, limit)
	if err != nil {
		// If expansion fails, just return FTS results
		return ftsResults, nil
	}

	return expanded, nil
}

// ftsSearch runs a full-text search against the nodes_fts virtual table
func (g *Graph) ftsSearch(query string, limit int) ([]SearchResult, error) {
	// Sanitize query for FTS — escape special FTS5 characters
	safeQuery := sanitizeFTSQuery(query)

	rows, err := g.db.Query(`
		SELECT
			n.id,
			n.title,
			n.summary,
			n.topic,
			rank
		FROM nodes_fts
		JOIN nodes n ON nodes_fts.id = n.id
		WHERE nodes_fts MATCH ?
		ORDER BY rank
		LIMIT ?
	`, safeQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		var rank sql.NullFloat64
		if err := rows.Scan(&r.FilePath, &r.Title, &r.Summary, &r.Topic, &rank); err != nil {
			return nil, fmt.Errorf("scan FTS row: %w", err)
		}
		if rank.Valid {
			r.Score = normalizeRank(rank.Float64)
		} else {
			r.Score = 1.0
		}
		r.Reason = "direct match"
		results = append(results, r)
	}

	return results, nil
}

// expandGraph follows edges from top FTS matches to find related files
func (g *Graph) expandGraph(ftsResults []SearchResult, limit int) ([]SearchResult, error) {
	seen := make(map[string]bool)
	for _, r := range ftsResults {
		seen[r.FilePath] = true
	}

	// Use top 3 FTS results as seeds for graph expansion
	seedCount := 3
	if len(ftsResults) < seedCount {
		seedCount = len(ftsResults)
	}

	var relatedResults []SearchResult
	for i := 0; i < seedCount; i++ {
		sourceID := ftsResults[i].FilePath

		rows, err := g.db.Query(`
			SELECT
				n.id,
				n.title,
				n.summary,
				n.topic,
				e.weight
			FROM edges e
			JOIN nodes n ON e.target_id = n.id
			WHERE e.source_id = ?
			AND e.edge_type IN ('related', 'references')
			AND n.node_type = 'file'
			ORDER BY e.weight DESC
			LIMIT 3
		`, sourceID)
		if err != nil {
			continue
		}
		defer rows.Close()

		for rows.Next() {
			var r SearchResult
			var weight float64
			if err := rows.Scan(&r.FilePath, &r.Title, &r.Summary, &r.Topic, &weight); err != nil {
				continue // Skip this row, continue iteration
			}

			if seen[r.FilePath] {
				continue
			}
			seen[r.FilePath] = true

			r.Score = weight * 0.7 // Related files score lower than direct matches
			r.Reason = fmt.Sprintf("related to %s", ftsResults[i].Title)
			relatedResults = append(relatedResults, r)
		}
	}

	// Merge FTS results with related results, maintaining order
	allResults := append(ftsResults, relatedResults...)

	// Cap at limit
	if len(allResults) > limit {
		allResults = allResults[:limit]
	}

	return allResults, nil
}

// sanitizeFTSQuery escapes special FTS5 characters in a user query
func sanitizeFTSQuery(query string) string {
	// FTS5 special characters: " * ( ) :
	safe := strings.ReplaceAll(query, `"`, `""`)

	// If the query contains FTS operators, pass through as-is
	if strings.ContainsAny(safe, "*+-^") {
		return safe
	}

	// Use token-based matching: each word is a separate term
	// This matches documents containing ANY of the words
	tokens := strings.Fields(safe)
	if len(tokens) == 0 {
		return `""`
	}
	if len(tokens) == 1 {
		return tokens[0]
	}
	// Join with OR for broader matching
	return strings.Join(tokens, " OR ")
}

// normalizeRank converts FTS5 rank to a 0-1 score
// FTS5 rank is negative (closer to 0 = better match), so we invert and normalize
func normalizeRank(rank float64) float64 {
	// FTS5 rank is typically negative; invert to get positive score
	if rank >= 0 {
		return 1.0
	}
	// Invert: -rank gives positive, then cap at 1.0
	score := -rank
	if score > 1.0 {
		score = 1.0
	}
	return score
}
