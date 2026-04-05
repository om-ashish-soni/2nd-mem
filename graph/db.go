package graph

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Graph wraps a SQLite knowledge graph database
type Graph struct {
	db *sql.DB
}

// Open opens the graph database at the given path, runs migrations, and returns a ready Graph
func Open(path string) (*Graph, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create graph directory: %w", err)
	}

	db, err := sql.Open("sqlite", path+"?_timeout=15000&_pragma=foreign_keys(1)&_pragma=busy_timeout(15000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	// Enable WAL mode explicitly
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable WAL mode: %w", err)
	}

	g := &Graph{db: db}
	if err := g.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return g, nil
}

// Close closes the underlying database
func (g *Graph) Close() error {
	return g.db.Close()
}

// DB returns the raw *sql.DB for advanced usage
func (g *Graph) DB() *sql.DB {
	return g.db
}

// migrate runs all pending migrations in order
func (g *Graph) migrate() error {
	// Create migrations tracking table if it doesn't exist
	if _, err := g.db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}

	// Get the last applied version
	var lastVersion int
	err := g.db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations`).Scan(&lastVersion)
	if err != nil {
		return fmt.Errorf("read last migration version: %w", err)
	}

	// Discover and run migrations
	entries, err := migrationFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version := parseVersion(entry.Name())
		if version <= lastVersion {
			continue
		}

		sqlBytes, err := migrationFS.ReadFile(filepath.Join("migrations", entry.Name()))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}

		if _, err := g.db.Exec(string(sqlBytes)); err != nil {
			return fmt.Errorf("run migration %s: %w", entry.Name(), err)
		}

		if _, err := g.db.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, version); err != nil {
			return fmt.Errorf("record migration %s: %w", entry.Name(), err)
		}
	}

	return nil
}

// parseVersion extracts the numeric prefix from a migration filename like "001_initial.sql"
func parseVersion(filename string) int {
	parts := strings.SplitN(filename, "_", 2)
	var v int
	fmt.Sscanf(parts[0], "%d", &v)
	return v
}

// Exists checks if a graph database exists at the given path
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Verify checks the integrity of the graph database
func (g *Graph) Verify() error {
	// Check that FTS index is consistent with nodes table
	var nodeCount, ftsCount int
	if err := g.db.QueryRow(`SELECT COUNT(*) FROM nodes`).Scan(&nodeCount); err != nil {
		return fmt.Errorf("count nodes: %w", err)
	}
	if err := g.db.QueryRow(`SELECT COUNT(*) FROM nodes_fts`).Scan(&ftsCount); err != nil {
		return fmt.Errorf("count FTS entries: %w", err)
	}

	if nodeCount != ftsCount {
		return fmt.Errorf("FTS index inconsistency: %d nodes but %d FTS entries", nodeCount, ftsCount)
	}

	// Check that edges have valid source/target nodes
	var orphanedEdges int
	err := g.db.QueryRow(`
		SELECT COUNT(*)
		FROM edges e
		LEFT JOIN nodes n1 ON e.source_id = n1.id
		LEFT JOIN nodes n2 ON e.target_id = n2.id
		WHERE n1.id IS NULL OR n2.id IS NULL
	`).Scan(&orphanedEdges)
	if err != nil {
		return fmt.Errorf("check orphaned edges: %w", err)
	}

	if orphanedEdges > 0 {
		return fmt.Errorf("found %d orphaned edges (edges without valid nodes)", orphanedEdges)
	}

	// Run SQLite integrity check
	var integrityResult string
	if err := g.db.QueryRow(`PRAGMA integrity_check`).Scan(&integrityResult); err != nil {
		return fmt.Errorf("integrity check query: %w", err)
	}

	if integrityResult != "ok" {
		return fmt.Errorf("database integrity check failed: %s", integrityResult)
	}

	return nil
}

// Remove deletes the graph database at the given path (and WAL/SHM files)
func Remove(path string) error {
	for _, ext := range []string{"", "-wal", "-shm"} {
		os.Remove(path + ext)
	}
	return nil
}
