package agent

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
	"secondmem/parsers"
	"secondmem/providers"
)

// ─────────────────────────────────────────────────────────────────────────────
// Public entry point
// ─────────────────────────────────────────────────────────────────────────────

// IngestPDF is the top-level entry point for all PDF files.
// It probes the document, selects a routing strategy, and runs the appropriate pipeline.
// strategy overrides automatic routing: "auto" | "flat" | "structured"
func IngestPDF(filePath, strategy string, opts IngestOptions) error {
	Info("ingest_pdf", "Starting PDF ingest", map[string]string{
		"file":     filePath,
		"strategy": strategy,
	})

	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Fast probe — metadata + page count, no full extraction
	probe, err := parsers.ProbeDocument(filePath)
	if err != nil {
		return fmt.Errorf("failed to probe PDF: %w", err)
	}

	// Scanned PDF — abort early with guidance
	if probe.IsLikelyScanned {
		fmt.Printf(`
⚠ This PDF appears to be scanned (image-only).
  secondmem cannot extract text from image-based PDFs.

  Options:
    1. Run OCR first then re-ingest:
         ocrmypdf %s output-ocr.pdf
         secondmem ingest output-ocr.pdf

    2. --ocr flag support is planned for v2:
         secondmem ingest --ocr %s  (coming soon)

  If the PDF does contain real text and this is a false positive,
  re-run with --pdf-strategy flat to force extraction.
`, filePath, filePath)
		return nil
	}

	// Determine effective strategy
	effective := resolveStrategy(strategy, probe, cfg)

	Info("ingest_pdf", fmt.Sprintf("Routing: %s (%d pages)", effective, probe.NumPages))

	switch effective {
	case "flat":
		return ingestTinyPDF(filePath, probe, cfg, opts)

	case "medium":
		doc, err := parsers.ParsePDFStructured(filePath, cfg.PDF.PagesPerChunk)
		if err != nil {
			return fmt.Errorf("structured extraction failed: %w", err)
		}
		printExtractionSummary(doc)
		if !opts.SkipConfirm {
			if !confirmProceed(len(doc.Sections)) {
				fmt.Println("Aborted.")
				return nil
			}
		}
		return ingestMediumPDF(filePath, doc, cfg, opts)

	case "large":
		doc, err := parsers.ParsePDFStructured(filePath, cfg.PDF.PagesPerChunk)
		if err != nil {
			return fmt.Errorf("structured extraction failed: %w", err)
		}
		printExtractionSummary(doc)
		if !opts.SkipConfirm {
			if !confirmProceed(len(doc.Sections) + 1) { // +1 for document record
				fmt.Println("Aborted.")
				return nil
			}
		}
		return ingestLargePDF(filePath, doc, cfg, opts)

	default:
		return fmt.Errorf("unknown PDF strategy %q — valid values: auto, flat, structured", effective)
	}
}

func resolveStrategy(strategy string, probe *parsers.PDFProbe, cfg *config.Config) string {
	if strategy == "flat" {
		return "flat"
	}
	if strategy == "structured" {
		// "structured" means force the full pipeline; use medium vs large threshold
		if probe.NumPages <= cfg.PDF.MediumMaxPages {
			return "medium"
		}
		return "large"
	}
	// "auto" or empty — size-based routing
	if probe.NumPages <= cfg.PDF.TinyMaxPages {
		return "flat"
	}
	if probe.NumPages <= cfg.PDF.MediumMaxPages {
		return "medium"
	}
	return "large"
}

// ─────────────────────────────────────────────────────────────────────────────
// FLAT pipeline — existing behaviour, unchanged
// ─────────────────────────────────────────────────────────────────────────────

func ingestTinyPDF(filePath string, probe *parsers.PDFProbe, cfg *config.Config, opts IngestOptions) error {
	// ParsePDFText prefers pdftotext over unidoc — important for unlicensed unidoc builds.
	content, err := parsers.ParsePDFText(filePath)
	if err != nil {
		return fmt.Errorf("PDF extraction failed: %w", err)
	}
	if len(strings.Fields(content)) == 0 {
		return fmt.Errorf("PDF produced no extractable text — it may be image-only or encrypted")
	}
	return IngestWithOptions(content, "pdf", opts)
}

// ─────────────────────────────────────────────────────────────────────────────
// MEDIUM pipeline — section-aware, no top-level document record
// ─────────────────────────────────────────────────────────────────────────────

func ingestMediumPDF(filePath string, doc *parsers.PDFDocument, cfg *config.Config, opts IngestOptions) error {
	llm, err := getLLMProvider(cfg)
	if err != nil {
		return fmt.Errorf("failed to get LLM provider: %w", err)
	}

	for i, section := range doc.Sections {
		fmt.Printf("  Ingesting section %d/%d: %q (pages %d–%d)\n",
			i+1, len(doc.Sections), section.Heading, section.PageStart, section.PageEnd)

		content, sourceType, err := prepareSection(doc, &section, i, cfg, llm)
		if err != nil {
			Warn("ingest_pdf", fmt.Sprintf("Section %d distillation failed, falling back to raw", i+1),
				map[string]string{"error": err.Error()})
			// Fallback: use enriched raw text
			content = buildEnrichedRaw(doc, &section, i)
			sourceType = buildSourceType(doc.Title, section.Heading)
		}

		sectionOpts := opts
		sectionOpts.SkipDedup = false // dedup per section is intentional
		if err := IngestWithOptions(content, sourceType, sectionOpts); err != nil {
			return fmt.Errorf("failed to ingest section %q: %w", section.Heading, err)
		}
	}
	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// LARGE pipeline — document record first, then per-chapter
// ─────────────────────────────────────────────────────────────────────────────

func ingestLargePDF(filePath string, doc *parsers.PDFDocument, cfg *config.Config, opts IngestOptions) error {
	// Document-level dedup check (LORE-PDF-004)
	fullText := buildFullText(doc)
	if already, date, _ := checkPDFAlreadyIngested(fullText); already && !opts.Force {
		fmt.Printf("PDF already ingested on %s (use --force to override)\n", date)
		return nil
	}

	llm, err := getLLMProvider(cfg)
	if err != nil {
		return fmt.Errorf("failed to get LLM provider: %w", err)
	}

	// Step 1: ingest document record (overview with TOC links)
	fmt.Printf("  Creating document record for %q...\n", doc.Title)
	docRecord := buildDocumentRecord(doc)
	docSourceType := "pdf:" + slugifyTitle(doc.Title)
	if err := IngestWithOptions(docRecord, docSourceType, opts); err != nil {
		return fmt.Errorf("failed to ingest document record: %w", err)
	}

	// Step 2: ingest each section with back-reference to document record
	for i, section := range doc.Sections {
		fmt.Printf("  Ingesting section %d/%d: %q (pages %d–%d)\n",
			i+1, len(doc.Sections), section.Heading, section.PageStart, section.PageEnd)

		content, sourceType, err := prepareSection(doc, &section, i, cfg, llm)
		if err != nil {
			Warn("ingest_pdf", fmt.Sprintf("Section %d distillation failed, falling back to raw", i+1),
				map[string]string{"error": err.Error()})
			content = buildEnrichedRaw(doc, &section, i)
			sourceType = buildSourceType(doc.Title, section.Heading)
		}

		if err := IngestWithOptions(content, sourceType, opts); err != nil {
			return fmt.Errorf("failed to ingest section %q: %w", section.Heading, err)
		}
	}

	// Step 3: record successful ingest in dedup log
	if err := recordPDFIngested(fullText, filepath.Base(filePath), doc.NumPages); err != nil {
		Warn("ingest_pdf", "Failed to write dedup log", map[string]string{"error": err.Error()})
	}

	return nil
}

// ─────────────────────────────────────────────────────────────────────────────
// LLM section distillation (LORE-PDF-003)
// ─────────────────────────────────────────────────────────────────────────────

// sectionDoc is the structured distillation of one PDF section produced by the LLM.
type sectionDoc struct {
	KeyArgument string   `json:"key_argument"`
	MainPoints  []string `json:"main_points"`
	DataPoints  []string `json:"data_points"`
	Quotes      []struct {
		Text string `json:"text"`
		Page int    `json:"page"`
	} `json:"quotes"`
	ConnectsTo []string `json:"connects_to"`
	FileName   string   `json:"filename"`
}

// prepareSection distils one PDF section via LLM and formats it for IngestWithOptions.
// Returns (formattedContent, sourceType, error).
// On LLM failure the caller falls back to buildEnrichedRaw.
func prepareSection(doc *parsers.PDFDocument, section *parsers.PDFSection, idx int,
	cfg *config.Config, llm providers.LLMProvider) (string, string, error) {

	// Determine adjacent section names for context
	prevTitle, nextTitle := "", ""
	if idx > 0 {
		prevTitle = doc.Sections[idx-1].Heading
	}
	if idx+1 < len(doc.Sections) {
		nextTitle = doc.Sections[idx+1].Heading
	}

	skillCtx := BuildSystemPrompt("INGEST")

	// Truncate section content to avoid blowing context window on very long sections
	sectionText := section.Content
	if len(strings.Fields(sectionText)) > cfg.PDF.SectionWordLimit {
		sectionText = truncateToWords(sectionText, cfg.PDF.SectionWordLimit)
	}

	userPrompt := fmt.Sprintf(`You are documenting a PDF section for an agent knowledge base.
Agents — not humans — will read this to answer questions.
Write dense, structured, precise knowledge. Never reproduce source text verbatim.

PDF: %s
Authors: %s
Section: %s  (section %d of %d, pages %d–%d)
Previous section: %s
Next section: %s

Extract and return JSON:
{
  "key_argument": "2-3 sentences: what is this section arguing or presenting?",
  "main_points": ["specific claim or finding", ...],
  "data_points": ["specific stat with page ref, e.g. '28.4 BLEU on WMT2014 (p.9)'", ...],
  "quotes": [{"text": "direct quote", "page": N}],
  "connects_to": ["name of logically related section"],
  "filename": "kebab-case-section-title.md"
}

Section text:
%s`,
		doc.Title, doc.Author,
		section.Heading, idx+1, len(doc.Sections), section.PageStart, section.PageEnd,
		prevTitle, nextTitle,
		sectionText,
	)

	response, err := llm.Complete(skillCtx, userPrompt)
	if err != nil {
		return "", "", fmt.Errorf("LLM distillation failed: %w", err)
	}

	sd, err := ParseJSON[sectionDoc](response)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse section doc JSON: %w", err)
	}

	formatted := formatSectionDoc(sd, doc, section)
	sourceType := buildSourceType(doc.Title, section.Heading)
	return formatted, sourceType, nil
}

// formatSectionDoc renders a sectionDoc into the KB .md file format.
// Matches the header conventions used by formatContent in agent/ingest.go.
func formatSectionDoc(sd *sectionDoc, doc *parsers.PDFDocument, section *parsers.PDFSection) string {
	var sb strings.Builder

	// Header — mirrors formatContent conventions + PDF-specific fields
	sb.WriteString(fmt.Sprintf("# %s\n\n", section.Heading))
	sb.WriteString(fmt.Sprintf("**Topic:** (classified during ingest)\n"))
	sb.WriteString(fmt.Sprintf("**Source:** %s\n", buildSourceType(doc.Title, section.Heading)))
	sb.WriteString(fmt.Sprintf("**Pages:** %d–%d\n", section.PageStart, section.PageEnd))
	sb.WriteString(fmt.Sprintf("**Document:** %s\n", doc.Title))
	if doc.Author != "" {
		sb.WriteString(fmt.Sprintf("**Author:** %s\n", doc.Author))
	}
	sb.WriteString(fmt.Sprintf("**Ingested:** %s\n", Now()))
	sb.WriteString("\n---\n\n")

	// Key argument
	if sd.KeyArgument != "" {
		sb.WriteString(fmt.Sprintf("## Key Argument\n\n%s\n\n", sd.KeyArgument))
	}

	// Main points
	if len(sd.MainPoints) > 0 {
		sb.WriteString("## Main Points\n\n")
		for _, p := range sd.MainPoints {
			sb.WriteString(fmt.Sprintf("- %s\n", p))
		}
		sb.WriteString("\n")
	}

	// Data points
	if len(sd.DataPoints) > 0 {
		sb.WriteString("## Data & Numbers\n\n")
		for _, dp := range sd.DataPoints {
			sb.WriteString(fmt.Sprintf("- %s\n", dp))
		}
		sb.WriteString("\n")
	}

	// Notable quotes
	if len(sd.Quotes) > 0 {
		sb.WriteString("## Notable Quotes\n\n")
		for _, q := range sd.Quotes {
			if q.Page > 0 {
				sb.WriteString(fmt.Sprintf("- \"%s\" *(p. %d)*\n", q.Text, q.Page))
			} else {
				sb.WriteString(fmt.Sprintf("- \"%s\"\n", q.Text))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("---\n\n## Related\n")
	return sb.String()
}

// buildEnrichedRaw is the fallback when LLM distillation fails.
// It wraps raw section content with document context — better than raw text alone.
func buildEnrichedRaw(doc *parsers.PDFDocument, section *parsers.PDFSection, idx int) string {
	return fmt.Sprintf("[PDF: %s | %s | Pages %d–%d | Section %d of %d]\n\n%s",
		doc.Title, section.Heading,
		section.PageStart, section.PageEnd,
		idx+1, len(doc.Sections),
		section.Content,
	)
}

// buildDocumentRecord generates the top-level overview entry for a large PDF.
// Ingested first so chapters can link back to it.
func buildDocumentRecord(doc *parsers.PDFDocument) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# %s\n\n", doc.Title))
	sb.WriteString(fmt.Sprintf("**Source:** pdf:%s\n", slugifyTitle(doc.Title)))
	if doc.Author != "" {
		sb.WriteString(fmt.Sprintf("**Author:** %s\n", doc.Author))
	}
	if doc.Subject != "" {
		sb.WriteString(fmt.Sprintf("**Subject:** %s\n", doc.Subject))
	}
	sb.WriteString(fmt.Sprintf("**Pages:** %d\n", doc.NumPages))
	sb.WriteString(fmt.Sprintf("**Ingested:** %s\n", Now()))
	sb.WriteString(fmt.Sprintf("**Sections:** %d\n", len(doc.Sections)))
	sb.WriteString("\n---\n\n")
	sb.WriteString("## Contents\n\n")

	for _, s := range doc.Sections {
		filename := toKebabCase(s.Heading) + ".md"
		sb.WriteString(fmt.Sprintf("- [%s](./%s) — pages %d–%d\n",
			s.Heading, filename, s.PageStart, s.PageEnd))
	}

	sb.WriteString("\n---\n\n## Related\n")
	return sb.String()
}

// ─────────────────────────────────────────────────────────────────────────────
// Document-level dedup log (LORE-PDF-004)
// ─────────────────────────────────────────────────────────────────────────────

// checkPDFAlreadyIngested returns (alreadyIngested, originalDate, error).
// Computes SHA256 of fullText and looks it up in the dedup log.
func checkPDFAlreadyIngested(fullText string) (bool, string, error) {
	logPath, err := getPDFIngestedLogPath()
	if err != nil {
		return false, "", err
	}

	hash := computeHash(fullText)

	f, err := os.Open(logPath)
	if os.IsNotExist(err) {
		return false, "", nil // log doesn't exist yet — not a duplicate
	}
	if err != nil {
		return false, "", fmt.Errorf("failed to open dedup log: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())
		if len(parts) >= 4 && parts[0] == hash {
			return true, parts[3], nil // parts[3] = ISO date
		}
	}
	return false, "", nil
}

// recordPDFIngested appends one line to the dedup log.
// Must be called ONLY after all sections are successfully ingested.
func recordPDFIngested(fullText, basename string, numPages int) error {
	logPath, err := getPDFIngestedLogPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open dedup log for writing: %w", err)
	}
	defer f.Close()

	hash := computeHash(fullText)
	line := fmt.Sprintf("%s %s %d %s\n", hash, basename, numPages, Now())
	_, err = f.WriteString(line)
	return err
}

func getPDFIngestedLogPath() (string, error) {
	logsPath, err := GetLogsPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(logsPath, "pdf-ingested.log"), nil
}

func computeHash(content string) string {
	h := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%x", h)
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// buildSourceType produces the structured sourceType string for KB provenance.
// e.g. "pdf:designing-data-intensive-applications:ch3-storage-and-retrieval"
func buildSourceType(docTitle, sectionHeading string) string {
	if sectionHeading == "" {
		return "pdf:" + slugifyTitle(docTitle)
	}
	return fmt.Sprintf("pdf:%s:%s", slugifyTitle(docTitle), slugifyTitle(sectionHeading))
}

// slugifyTitle converts a human title to a URL/filename-safe slug.
func slugifyTitle(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)
	// Replace non-alphanumeric runs with a single hyphen
	var sb strings.Builder
	prevHyphen := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
			prevHyphen = false
		} else if !prevHyphen {
			sb.WriteRune('-')
			prevHyphen = true
		}
	}
	result := strings.Trim(sb.String(), "-")
	if len(result) > 60 {
		result = result[:60]
	}
	return result
}

// buildFullText concatenates all section content for hashing purposes.
func buildFullText(doc *parsers.PDFDocument) string {
	var sb strings.Builder
	for _, s := range doc.Sections {
		sb.WriteString(s.Content)
	}
	return sb.String()
}

// truncateToWords returns the first n words of text joined by spaces.
func truncateToWords(text string, n int) string {
	words := strings.Fields(text)
	if len(words) <= n {
		return text
	}
	return strings.Join(words[:n], " ") + " ..."
}

// printExtractionSummary shows the detected section plan before any LLM calls.
func printExtractionSummary(doc *parsers.PDFDocument) {
	fmt.Printf("\nDocument: %s", doc.Title)
	if doc.Author != "" {
		fmt.Printf(" — %s", doc.Author)
	}
	fmt.Printf(" (%d pages, %d sections)\n\n", doc.NumPages, len(doc.Sections))
	fmt.Println("Detected sections:")
	for i, s := range doc.Sections {
		words := s.WordCount
		if words == 0 {
			words = len(strings.Fields(s.Content))
		}
		fmt.Printf("  %2d. %-45s pages %3d–%-3d  ~%d words\n",
			i+1, truncate(s.Heading, 45), s.PageStart, s.PageEnd, words)
	}
	fmt.Println()
}

// confirmProceed prints a cost estimate and prompts Y/n.
// Returns true if the user wants to proceed.
func confirmProceed(numLLMCalls int) bool {
	// Rough token estimate: 3000 tokens input + 800 output per call
	inputTokens := numLLMCalls * 3000
	outputTokens := numLLMCalls * 800

	fmt.Printf("Estimated LLM calls: %d\n", numLLMCalls)
	fmt.Printf("Estimated tokens: ~%d input / ~%d output\n\n", inputTokens, outputTokens)
	fmt.Printf("Estimated cost by provider:\n")
	fmt.Printf("  GitHub Copilot:      $0.00  (subscription)\n")
	fmt.Printf("  Groq free:           $0.00  (within daily limit)\n")
	fmt.Printf("  Anthropic Haiku:    ~$%.2f\n", float64(inputTokens)*0.00000025+float64(outputTokens)*0.00000125)
	fmt.Printf("  OpenAI gpt-4o-mini: ~$%.2f\n", float64(inputTokens)*0.00000015+float64(outputTokens)*0.00000060)
	fmt.Printf("  OpenAI gpt-4o:      ~$%.2f\n\n", float64(inputTokens)*0.0000025+float64(outputTokens)*0.00001)

	fmt.Print("Proceed? [Y/n]: ")
	var resp string
	fmt.Scanln(&resp)
	resp = strings.TrimSpace(strings.ToLower(resp))
	return resp == "" || resp == "y" || resp == "yes"
}
