-- LORE-GRAPH-001: Initial schema
-- Every .md knowledge file is a node
CREATE TABLE IF NOT EXISTS nodes (
  id           TEXT PRIMARY KEY,
  title        TEXT NOT NULL,
  node_type    TEXT NOT NULL DEFAULT 'file',
  topic        TEXT,
  summary      TEXT,
  keywords     TEXT,
  tags         TEXT,
  source_type  TEXT,
  line_count   INTEGER,
  created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Full-text search index over title + summary + keywords
CREATE VIRTUAL TABLE IF NOT EXISTS nodes_fts USING fts5(
  id UNINDEXED,
  title,
  summary,
  keywords,
  content='nodes',
  content_rowid='rowid'
);

-- Directed edges between nodes
CREATE TABLE IF NOT EXISTS edges (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  source_id   TEXT NOT NULL,
  target_id   TEXT NOT NULL,
  edge_type   TEXT NOT NULL,
  weight      REAL DEFAULT 1.0,
  created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (source_id) REFERENCES nodes(id),
  FOREIGN KEY (target_id) REFERENCES nodes(id)
);

-- Directory nodes
CREATE TABLE IF NOT EXISTS directories (
  id           TEXT PRIMARY KEY,
  parent_id    TEXT,
  name         TEXT NOT NULL,
  summary      TEXT,
  key_concepts TEXT,
  file_count   INTEGER DEFAULT 0,
  updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for fast lookup
CREATE INDEX IF NOT EXISTS idx_nodes_topic     ON nodes(topic);
CREATE INDEX IF NOT EXISTS idx_nodes_updated   ON nodes(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_edges_source    ON edges(source_id);
CREATE INDEX IF NOT EXISTS idx_edges_target    ON edges(target_id);
CREATE INDEX IF NOT EXISTS idx_edges_type      ON edges(edge_type);
CREATE INDEX IF NOT EXISTS idx_dirs_parent     ON directories(parent_id);

-- Unique constraint on edges to avoid duplicates
CREATE UNIQUE INDEX IF NOT EXISTS idx_edges_unique ON edges(source_id, target_id, edge_type);
