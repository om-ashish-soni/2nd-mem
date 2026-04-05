package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/agent"
	"secondmem/config"
	"secondmem/graph"

	"github.com/spf13/cobra"
)

var graphCmd = &cobra.Command{
	Use:   "graph",
	Short: "Inspect and manage the knowledge graph",
	Long:  `Commands for inspecting, debugging, and managing the SQLite knowledge graph.`,
}

var graphRebuildCmd = &cobra.Command{
	Use:   "rebuild",
	Short: "Rebuild graph.db from all .md files",
	Long: `Rebuild the knowledge graph by re-reading all .md content files.
This requires LLM calls for metadata extraction and may take some time.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		llm, err := agent.GetLLMProvider(cfg)
		if err != nil {
			fmt.Printf("Error getting LLM provider: %v\n", err)
			os.Exit(1)
		}

		knowledgePath, err := agent.GetKnowledgePath()
		if err != nil {
			fmt.Printf("Error getting knowledge path: %v\n", err)
			os.Exit(1)
		}

		mdFiles, err := graph.ListMDFiles(knowledgePath)
		if err != nil {
			fmt.Printf("Error scanning knowledge base: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Scanning knowledge base...\n")
		fmt.Printf("Found %d .md files to index\n", len(mdFiles))
		fmt.Printf("\nRe-extracting metadata (this requires LLM calls):\n")

		metadata := make(map[string]*graph.NodeMetadata)
		for i, relPath := range mdFiles {
			fullPath := filepath.Join(knowledgePath, relPath)
			content, err := os.ReadFile(fullPath)
			if err != nil {
				fmt.Printf("  [%d/%d] SKIP %s (read error)\n", i+1, len(mdFiles), relPath)
				continue
			}

			contentStr := string(content)
			if strings.TrimSpace(contentStr) == "" {
				fmt.Printf("  [%d/%d] SKIP %s (empty)\n", i+1, len(mdFiles), relPath)
				continue
			}

			meta, err := graph.ExtractMetadata(llm, contentStr)
			if err != nil {
				fmt.Printf("  [%d/%d] SKIP %s (metadata error: %v)\n", i+1, len(mdFiles), relPath, err)
				continue
			}

			metadata[relPath] = meta
			fmt.Printf("  [%d/%d] OK   %s\n", i+1, len(mdFiles), relPath)
		}

		stats, err := graph.RebuildFromMetadata(cfg.Graph.DBPath, knowledgePath, metadata)
		if err != nil {
			fmt.Printf("Error rebuilding graph: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\ngraph.db rebuilt\n")
		fmt.Printf("  Nodes:       %d\n", stats.Nodes)
		fmt.Printf("  Edges:       %d\n", stats.Edges)
		fmt.Printf("  Directories: %d\n", stats.Directories)
		fmt.Printf("  Files scanned: %d\n", stats.FilesScanned)
	},
}

var graphStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show knowledge graph statistics",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		if !graph.Exists(cfg.Graph.DBPath) {
			fmt.Println("graph.db not found. Run 'secondmem graph rebuild' to build it.")
			return
		}

		g, err := graph.Open(cfg.Graph.DBPath)
		if err != nil {
			fmt.Printf("Error opening graph: %v\n", err)
			os.Exit(1)
		}
		defer g.Close()

		var nodeCount, dirCount, edgeCount, ftsCount int
		g.DB().QueryRow(`SELECT COUNT(*) FROM nodes WHERE node_type = 'file'`).Scan(&nodeCount)
		g.DB().QueryRow(`SELECT COUNT(*) FROM directories`).Scan(&dirCount)
		g.DB().QueryRow(`SELECT COUNT(*) FROM edges`).Scan(&edgeCount)
		g.DB().QueryRow(`SELECT COUNT(*) FROM nodes_fts`).Scan(&ftsCount)

		info, err := os.Stat(cfg.Graph.DBPath)
		var sizeStr string
		if err == nil {
			sizeStr = formatBytes(info.Size())
		}

		fmt.Println("Knowledge Graph Stats")
		fmt.Printf("  Nodes (files):       %d\n", nodeCount)
		fmt.Printf("  Directory nodes:      %d\n", dirCount)
		fmt.Printf("  Edges (relations):   %d\n", edgeCount)
		fmt.Printf("  FTS index entries:   %d\n", ftsCount)
		fmt.Printf("  graph.db size:       %s\n", sizeStr)

		fmt.Println("\nTop topics by file count:")
		rows, _ := g.DB().Query(`
			SELECT topic, COUNT(*) as cnt FROM nodes
			WHERE node_type = 'file' AND topic IS NOT NULL
			GROUP BY topic ORDER BY cnt DESC LIMIT 5
		`)
		defer rows.Close()
		for rows.Next() {
			var topic string
			var count int
			rows.Scan(&topic, &count)
			fmt.Printf("  %-20s %d files\n", topic, count)
		}

		fmt.Println("\nMost connected nodes (highest edge count):")
		rows2, _ := g.DB().Query(`
			SELECT n.id, COUNT(*) as cnt
			FROM edges e
			JOIN nodes n ON (e.source_id = n.id OR e.target_id = n.id)
			GROUP BY n.id
			ORDER BY cnt DESC
			LIMIT 3
		`)
		defer rows2.Close()
		for rows2.Next() {
			var id string
			var count int
			rows2.Scan(&id, &count)
			fmt.Printf("  %-40s %d connections\n", id, count)
		}
	},
}

var graphSearchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search the knowledge graph using FTS",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		if !graph.Exists(cfg.Graph.DBPath) {
			fmt.Println("graph.db not found. Run 'secondmem graph rebuild' to build it.")
			return
		}

		g, err := graph.Open(cfg.Graph.DBPath)
		if err != nil {
			fmt.Printf("Error opening graph: %v\n", err)
			os.Exit(1)
		}
		defer g.Close()

		query := strings.Join(args, " ")
		fmt.Printf("FTS results for %q:\n\n", query)

		results, err := g.FindRelevantFiles(query, 10)
		if err != nil {
			fmt.Printf("Search error: %v\n", err)
			os.Exit(1)
		}

		if len(results) == 0 {
			fmt.Println("No results found.")
			return
		}

		fmt.Printf("  %-6s %-40s %s\n", "Score", "File", "Summary")
		for _, r := range results {
			fmt.Printf("  %-6.2f %-40s %s\n", r.Score, r.FilePath, truncate(r.Summary, 60))
		}

		fmt.Println("\nRelated via edges:")
		for _, r := range results {
			rows, _ := g.DB().Query(`
				SELECT target_id, weight FROM edges
				WHERE source_id = ? AND edge_type IN ('related', 'references')
				ORDER BY weight DESC LIMIT 3
			`, r.FilePath)
			defer rows.Close()
			for rows.Next() {
				var target string
				var weight float64
				rows.Scan(&target, &weight)
				fmt.Printf("  %s -> %s (weight: %.2f)\n", r.FilePath, target, weight)
			}
		}
	},
}

var graphConnectionsCmd = &cobra.Command{
	Use:   "connections <file>",
	Short: "Show all connections for a specific file",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		if !graph.Exists(cfg.Graph.DBPath) {
			fmt.Println("graph.db not found. Run 'secondmem graph rebuild' to build it.")
			return
		}

		g, err := graph.Open(cfg.Graph.DBPath)
		if err != nil {
			fmt.Printf("Error opening graph: %v\n", err)
			os.Exit(1)
		}
		defer g.Close()

		filePath := args[0]

		fmt.Printf("Connections for %s:\n\n", filePath)

		fmt.Println("Outgoing edges:")
		rows, _ := g.DB().Query(`
			SELECT e.target_id, e.edge_type, e.weight, n.title
			FROM edges e
			LEFT JOIN nodes n ON e.target_id = n.id
			WHERE e.source_id = ?
			ORDER BY e.weight DESC
		`, filePath)
		defer rows.Close()
		found := false
		for rows.Next() {
			var target, edgeType string
			var weight float64
			rows.Scan(&target, &edgeType, &weight)
			fmt.Printf("  -> %-40s (%s, weight: %.2f)\n", target, edgeType, weight)
			found = true
		}
		if !found {
			fmt.Println("  (none)")
		}

		fmt.Println("\nIncoming edges:")
		rows2, _ := g.DB().Query(`
			SELECT e.source_id, e.edge_type, e.weight, n.title
			FROM edges e
			LEFT JOIN nodes n ON e.source_id = n.id
			WHERE e.target_id = ?
			ORDER BY e.weight DESC
		`, filePath)
		defer rows2.Close()
		found = false
		for rows2.Next() {
			var source, edgeType string
			var weight float64
			rows2.Scan(&source, &edgeType, &weight)
			fmt.Printf("  <- %-40s (%s, weight: %.2f)\n", source, edgeType, weight)
			found = true
		}
		if !found {
			fmt.Println("  (none)")
		}
	},
}

var graphValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate graph vs filesystem",
	Long: `Check for discrepancies between the knowledge graph and the filesystem.
Reports files on disk missing from graph and graph nodes with no file on disk.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		knowledgePath, err := agent.GetKnowledgePath()
		if err != nil {
			fmt.Printf("Error getting knowledge path: %v\n", err)
			os.Exit(1)
		}

		if !graph.Exists(cfg.Graph.DBPath) {
			fmt.Println("graph.db not found. Run 'secondmem graph rebuild' to build it.")
			return
		}

		g, err := graph.Open(cfg.Graph.DBPath)
		if err != nil {
			fmt.Printf("Error opening graph: %v\n", err)
			os.Exit(1)
		}
		defer g.Close()

		diskFiles := make(map[string]bool)
		filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			rel, _ := filepath.Rel(knowledgePath, path)
			if !strings.HasSuffix(rel, "hierarchy.md") {
				diskFiles[rel] = true
			}
			return nil
		})

		graphFiles := make(map[string]bool)
		rows, _ := g.DB().Query(`SELECT id FROM nodes WHERE node_type = 'file'`)
		defer rows.Close()
		for rows.Next() {
			var id string
			rows.Scan(&id)
			graphFiles[id] = true
		}

		var missing []string
		for f := range diskFiles {
			if !graphFiles[f] {
				missing = append(missing, f)
			}
		}

		var orphaned []string
		for f := range graphFiles {
			if !diskFiles[f] {
				orphaned = append(orphaned, f)
			}
		}

		fmt.Println("Graph Validation Results")
		fmt.Printf("  Files on disk:  %d\n", len(diskFiles))
		fmt.Printf("  Nodes in graph: %d\n", len(graphFiles))

		if len(missing) > 0 {
			fmt.Printf("\n%d file(s) on disk missing from graph:\n", len(missing))
			for _, f := range missing {
				fmt.Printf("  - %s\n", f)
			}
		} else {
			fmt.Println("\nAll files on disk are indexed in the graph.")
		}

		if len(orphaned) > 0 {
			fmt.Printf("\n%d node(s) in graph with no file on disk:\n", len(orphaned))
			for _, f := range orphaned {
				fmt.Printf("  - %s\n", f)
			}
		} else {
			fmt.Println("All graph nodes have corresponding files on disk.")
		}

		if len(missing) == 0 && len(orphaned) == 0 {
			fmt.Println("\nGraph is in sync with filesystem.")
		}
	},
}

func init() {
	rootCmd.AddCommand(graphCmd)
	graphCmd.AddCommand(graphRebuildCmd)
	graphCmd.AddCommand(graphStatsCmd)
	graphCmd.AddCommand(graphSearchCmd)
	graphCmd.AddCommand(graphConnectionsCmd)
	graphCmd.AddCommand(graphValidateCmd)
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
