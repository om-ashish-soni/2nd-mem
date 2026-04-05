package graph

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesDatabase(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	defer g.Close()

	if !Exists(path) {
		t.Fatal("graph.db should exist after Open()")
	}

	// Verify tables exist
	tables := []string{"nodes", "nodes_fts", "edges", "directories", "schema_migrations"}
	for _, table := range tables {
		var count int
		err := g.db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		if err != nil {
			t.Fatalf("query sqlite_master for %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("table %s not found", table)
		}
	}
}

func TestOpenIdempotent(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g1, err := Open(path)
	if err != nil {
		t.Fatalf("first Open() error: %v", err)
	}
	g1.Close()

	g2, err := Open(path)
	if err != nil {
		t.Fatalf("second Open() error: %v", err)
	}
	defer g2.Close()
}

func TestExists(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	if Exists(path) {
		t.Fatal("Exists() should be false for non-existent file")
	}

	f, _ := os.Create(path)
	f.Close()

	if !Exists(path) {
		t.Fatal("Exists() should be true for existing file")
	}
}

func TestRemove(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g, _ := Open(path)
	g.Close()

	if err := Remove(path); err != nil {
		t.Fatalf("Remove() error: %v", err)
	}

	if Exists(path) {
		t.Fatal("graph.db should not exist after Remove()")
	}
}

func TestMigrationVersionTracking(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	defer g.Close()

	var version int
	err = g.db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version)
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	if version < 1 {
		t.Errorf("expected migration version >= 1, got %d", version)
	}
}

func TestWALMode(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "graph.db")

	g, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	defer g.Close()

	var journalMode string
	err = g.db.QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	if err != nil {
		t.Fatalf("PRAGMA journal_mode error: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("expected WAL mode, got: %s", journalMode)
	}
}
