package agent

import (
	"fmt"
	"strings"

	"secondmem/providers"
)

// ConflictResult represents a detected conflict
type ConflictResult struct {
	HasConflict bool       `json:"has_conflict"`
	Conflicts   []Conflict `json:"conflicts"`
}

// Conflict represents a single conflicting statement
type Conflict struct {
	Existing string `json:"existing"`
	New      string `json:"new"`
	Reason   string `json:"reason"`
}

// DetectConflicts checks if new content contradicts existing content
func DetectConflicts(newContent, existingContent string, llm providers.LLMProvider) (*ConflictResult, error) {
	if strings.TrimSpace(existingContent) == "" {
		return &ConflictResult{HasConflict: false}, nil
	}

	skillContext := BuildSystemPrompt("CONFLICT-DETECTION")

	userPrompt := fmt.Sprintf(`Compare these two knowledge entries for contradictions:

Existing knowledge:
%s

New knowledge:
%s

Identify any contradictory statements. Return JSON:
{
  "has_conflict": true/false,
  "conflicts": [
    {"existing": "...", "new": "...", "reason": "..."}
  ]
}`, truncate(existingContent, 3000), truncate(newContent, 3000))

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("conflict detection failed: %w", err)
	}

	result, err := ParseJSON[ConflictResult](response)
	if err != nil {
		return &ConflictResult{HasConflict: false}, nil
	}

	return result, nil
}

// ConflictResolution represents user's decision on how to handle a conflict
type ConflictResolution int

const (
	ResolutionSkip ConflictResolution = iota
	ResolutionOverwrite
	ResolutionMerge
	ResolutionFlag
)

// FormatConflictReport creates a human-readable conflict report
func FormatConflictReport(result *ConflictResult) string {
	if !result.HasConflict {
		return "No conflicts detected."
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("⚠ %d conflict(s) detected:\n\n", len(result.Conflicts)))

	for i, c := range result.Conflicts {
		sb.WriteString(fmt.Sprintf("Conflict %d:\n", i+1))
		sb.WriteString(fmt.Sprintf("  Existing: %s\n", truncate(c.Existing, 200)))
		sb.WriteString(fmt.Sprintf("  New:      %s\n", truncate(c.New, 200)))
		sb.WriteString(fmt.Sprintf("  Reason:   %s\n\n", c.Reason))
	}

	sb.WriteString("Resolution options:\n")
	sb.WriteString("  skip     - Keep existing, discard new\n")
	sb.WriteString("  overwrite - Replace existing with new\n")
	sb.WriteString("  merge    - Combine both (may need manual review)\n")
	sb.WriteString("  flag     - Add conflict marker for later review\n")

	return sb.String()
}
