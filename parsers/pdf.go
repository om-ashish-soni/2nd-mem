package parsers

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/unidoc/unipdf/v3/core"
	"github.com/unidoc/unipdf/v3/extractor"
	"github.com/unidoc/unipdf/v3/model"
)

// ParsePDFText extracts all text from a PDF as a single string.
// Uses pdftotext when available (better quality), falls back to unidoc.
// This is the preferred function for the flat ingestion path.
func ParsePDFText(filePath string) (string, error) {
	pages, err := extractPagesText(filePath)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, p := range pages {
		sb.WriteString(p.Text)
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

// ParsePDF extracts text from a PDF file.
// Returns a single concatenated string — preserved for tiny PDF path and backwards compat.
// NOTE: uses unidoc only; prefer ParsePDFText which uses pdftotext when available.
func ParsePDF(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	pdfReader, err := model.NewPdfReader(file)
	if err != nil {
		return "", fmt.Errorf("failed to read PDF: %w", err)
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return "", fmt.Errorf("failed to get page count: %w", err)
	}

	var text string
	for i := 1; i <= numPages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			continue
		}

		ex, err := extractor.New(page)
		if err != nil {
			continue
		}

		pageText, err := ex.ExtractText()
		if err != nil {
			continue
		}

		text += pageText + "\n"
	}

	return text, nil
}

// --- Structured extraction types ---

// PDFProbe is the result of a fast pre-scan that reads metadata and page count only.
// No full text extraction is performed. Used for routing before committing LLM work.
type PDFProbe struct {
	NumPages        int
	EstimatedWords  int    // NumPages * 250 (conservative heuristic)
	Title           string
	Author          string
	IsLikelyScanned bool   // true when avg words/page < 10 on a sample of pages
}

// PDFDocument is the fully extracted and structure-detected representation of a PDF.
type PDFDocument struct {
	Title    string
	Author   string
	Subject  string
	NumPages int
	Sections []PDFSection
}

// PDFSection is one logical unit of a PDF — a chapter, section, or page-range block.
type PDFSection struct {
	Heading   string // empty when Strategy C (page-range fallback)
	Level     int    // 1=chapter, 2=section, 3=subsection
	PageStart int
	PageEnd   int
	Content   string
	WordCount int
	Strategy  string // "outline" | "heuristic" | "page-range"
}

// knownHeadings is the list of common academic and technical document section names
// used in Strategy B heading detection.
var knownHeadings = map[string]bool{
	"abstract": true, "introduction": true, "background": true,
	"related work": true, "related works": true, "motivation": true,
	"problem statement": true, "methodology": true, "method": true,
	"methods": true, "approach": true, "model": true, "architecture": true,
	"implementation": true, "experiments": true, "experimental setup": true,
	"experimental results": true, "evaluation": true, "results": true,
	"discussion": true, "analysis": true, "conclusion": true, "conclusions": true,
	"future work": true, "references": true, "appendix": true,
	"acknowledgements": true, "acknowledgments": true, "overview": true,
	"preliminaries": true, "notation": true, "contributions": true,
	"limitations": true, "ethics statement": true,
}

// numberedSectionRe matches real section headings: "1 Introduction", "3.2 Method", "Chapter 3 Results"
// The title text must start with an uppercase letter after the number.
// It must NOT contain a lowercase word immediately following the number (that would be a list item).
var numberedSectionRe = regexp.MustCompile(`^(?:(?:Chapter|Section|Part)\s+)?\d+(?:\.\d+)*\.?\s{1,8}[A-Z][a-zA-Z]`)

// allCapsRe matches lines that are predominantly uppercase (heading style)
var allCapsRe = regexp.MustCompile(`^[A-Z][A-Z\s\d\-:]{3,60}$`)

// ProbeDocument performs a fast pre-scan: reads metadata and page count only.
// Does NOT perform full text extraction. Safe to call before routing decisions.
func ProbeDocument(filePath string) (*PDFProbe, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	pdfReader, err := model.NewPdfReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF: %w", err)
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return nil, fmt.Errorf("failed to get page count: %w", err)
	}

	probe := &PDFProbe{
		NumPages:       numPages,
		EstimatedWords: numPages * 250,
	}

	// Extract metadata (best-effort — missing metadata is not an error)
	if info, err := pdfReader.GetPdfInfo(); err == nil && info != nil {
		probe.Title = pdfObjectString(info.Title)
		probe.Author = pdfObjectString(info.Author)
	}

	// Sample page text to detect scanned PDFs.
	// Prefer pdftotext when available — unidoc's unlicensed copy extracts poorly,
	// which would cause false-positive scanned detection on real text PDFs.
	probe.IsLikelyScanned = detectScanned(filePath, pdfReader, numPages)

	return probe, nil
}

// detectScanned returns true when the PDF appears to be image-only (scanned).
// Uses pdftotext when available (reliable), falls back to unidoc sampling.
// The 10-words-per-page threshold filters out image-only pages while being
// generous enough for math-heavy papers that have lower word density.
func detectScanned(filePath string, pdfReader *model.PdfReader, numPages int) bool {
	// Fast path: pdftotext is reliable even without unidoc license
	if pdfToTextAvailable() {
		cmd := exec.Command("pdftotext", "-f", "1", "-l", "3", filePath, "-")
		out, err := cmd.Output()
		if err == nil {
			words := len(strings.Fields(string(out)))
			// 3 pages sampled; < 30 words total (< 10/page) → likely scanned
			return words < 30
		}
	}

	// Fallback: sample via unidoc (may undercount for unlicensed builds)
	samplePages := 5
	if numPages < samplePages {
		samplePages = numPages
	}
	total := 0
	for i := 1; i <= samplePages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			continue
		}
		ex, err := extractor.New(page)
		if err != nil {
			continue
		}
		text, _ := ex.ExtractText()
		total += len(strings.Fields(text))
	}
	if samplePages == 0 {
		return false
	}
	// Use a lower threshold for unidoc (5 vs 10) since it undercounts
	return (total / samplePages) < 5
}

// ParsePDFStructured extracts text with structural awareness.
// Strategy A (PDF outline tree) is attempted first, then Strategy B (text heuristics),
// then Strategy C (page-range fallback). Existing ParsePDF() is not affected.
func ParsePDFStructured(filePath string, pagesPerChunk int) (*PDFDocument, error) {
	if pagesPerChunk <= 0 {
		pagesPerChunk = 20
	}

	// Prefer pdftotext when available — better quality for complex layouts
	pages, err := extractPagesText(filePath)
	if err != nil {
		return nil, fmt.Errorf("text extraction failed: %w", err)
	}

	doc := &PDFDocument{}

	// Re-open for metadata (pdftotext doesn't expose it)
	func() {
		file, ferr := os.Open(filePath)
		if ferr != nil {
			return
		}
		defer file.Close()
		pdfReader, rerr := model.NewPdfReader(file)
		if rerr != nil {
			return
		}
		doc.NumPages, _ = pdfReader.GetNumPages()
		if info, ierr := pdfReader.GetPdfInfo(); ierr == nil && info != nil {
			doc.Title = pdfObjectString(info.Title)
			doc.Author = pdfObjectString(info.Author)
			doc.Subject = pdfObjectString(info.Subject)
		}
	}()

	if doc.NumPages == 0 {
		doc.NumPages = len(pages)
	}

	// Fallback title from filename
	if doc.Title == "" {
		base := filepath.Base(filePath)
		doc.Title = strings.TrimSuffix(base, filepath.Ext(base))
	}

	// Strategy B — text heuristics on per-page content
	sections := detectSectionsHeuristic(pages)

	// Strategy C — page-range fallback when heuristics yield < 2 sections
	if len(sections) < 2 {
		sections = buildPageRangeChunks(pages, pagesPerChunk)
	}

	// Populate word counts and filter empty sections
	var finalSections []PDFSection
	for _, s := range sections {
		s.WordCount = len(strings.Fields(s.Content))
		if s.WordCount > 0 {
			finalSections = append(finalSections, s)
		}
	}
	doc.Sections = finalSections

	return doc, nil
}

// extractPagesText returns per-page text using pdftotext if available, else unidoc.
func extractPagesText(filePath string) ([]pageText, error) {
	if pdfToTextAvailable() {
		return extractWithPDFToText(filePath)
	}
	return extractWithUnidoc(filePath)
}

type pageText struct {
	PageNumber int
	Text       string
}

func pdfToTextAvailable() bool {
	_, err := exec.LookPath("pdftotext")
	return err == nil
}

// extractWithPDFToText uses pdftotext for higher-quality extraction.
// Outputs one page per invocation with -f/-l flags.
func extractWithPDFToText(filePath string) ([]pageText, error) {
	// First call: get page count via pdfinfo
	numPages, err := getPDFPageCount(filePath)
	if err != nil {
		// pdfinfo might not be available — fall back to unidoc
		return extractWithUnidoc(filePath)
	}

	pages := make([]pageText, 0, numPages)
	for i := 1; i <= numPages; i++ {
		cmd := exec.Command("pdftotext", "-f", fmt.Sprintf("%d", i),
			"-l", fmt.Sprintf("%d", i), "-layout", "-enc", "UTF-8", filePath, "-")
		out, err := cmd.Output()
		if err != nil {
			pages = append(pages, pageText{PageNumber: i, Text: ""})
			continue
		}
		pages = append(pages, pageText{PageNumber: i, Text: string(out)})
	}
	return pages, nil
}

func getPDFPageCount(filePath string) (int, error) {
	cmd := exec.Command("pdfinfo", filePath)
	out, err := cmd.Output()
	if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "Pages:") {
			var n int
			fmt.Sscanf(strings.TrimPrefix(line, "Pages:"), " %d", &n)
			if n > 0 {
				return n, nil
			}
		}
	}
	return 0, fmt.Errorf("page count not found in pdfinfo output")
}

func extractWithUnidoc(filePath string) ([]pageText, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	pdfReader, err := model.NewPdfReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read PDF: %w", err)
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return nil, fmt.Errorf("failed to get page count: %w", err)
	}

	pages := make([]pageText, 0, numPages)
	for i := 1; i <= numPages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			pages = append(pages, pageText{PageNumber: i, Text: ""})
			continue
		}
		ex, err := extractor.New(page)
		if err != nil {
			pages = append(pages, pageText{PageNumber: i, Text: ""})
			continue
		}
		text, err := ex.ExtractText()
		if err != nil {
			pages = append(pages, pageText{PageNumber: i, Text: ""})
			continue
		}
		pages = append(pages, pageText{PageNumber: i, Text: text})
	}
	return pages, nil
}

// numericOnlyRe matches lines that are purely numbers, spaces, dots — axis labels, table data
var numericOnlyRe = regexp.MustCompile(`^[\d\s.,\-+%e]+$`)

// spacedCapsRe matches text where a word is spelled with spaces between letters: "A T T E N T I O N"
var spacedCapsRe = regexp.MustCompile(`^(?:[A-Z]\s){2,}[A-Z]\S*`)

// collapseSpacedCaps removes spaces between single uppercase letters to recover small-caps text.
// pdftotext renders small-caps as "A T T E N T I O N" — collapse to "ATTENTION".
// "A N I MAGE IS W ORTH" → "ANIMAGE IS WORTH"
func collapseSpacedCaps(s string) string {
	words := strings.Fields(s)
	if len(words) < 3 {
		return s
	}
	// Count single-uppercase-letter tokens
	singleCount := 0
	for _, w := range words {
		if len(w) == 1 && w[0] >= 'A' && w[0] <= 'Z' {
			singleCount++
		}
	}
	// Only collapse if > 35% of tokens are single letters (arXiv small-caps signal)
	if singleCount*3 <= len(words) {
		return s
	}
	// Rebuild: merge consecutive single-letter tokens, keep space before longer words
	var sb strings.Builder
	i := 0
	for i < len(words) {
		w := words[i]
		if len(w) == 1 && w[0] >= 'A' && w[0] <= 'Z' {
			// Merge run of single letters
			for i < len(words) && len(words[i]) == 1 && words[i][0] >= 'A' && words[i][0] <= 'Z' {
				sb.WriteString(words[i])
				i++
			}
		} else {
			if sb.Len() > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(w)
			i++
		}
	}
	return sb.String()
}

// detectSectionsHeuristic implements Strategy B: heading detection via text patterns.
// Returns detected sections; caller falls through to Strategy C if < 2 are found.
func detectSectionsHeuristic(pages []pageText) []PDFSection {
	type boundary struct {
		pageIdx int
		heading string
		level   int
	}

	var boundaries []boundary

	for pageIdx, p := range pages {
		lines := strings.Split(p.Text, "\n")
		for lineIdx, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			// Pre-filter: skip lines that are purely numeric/symbolic (axis labels, table data)
			if numericOnlyRe.MatchString(line) {
				continue
			}
			// Skip very short lines (single words, single chars, lone digits)
			wordCount := len(strings.Fields(line))
			if wordCount < 2 && len(line) < 15 {
				continue
			}
			// Skip lines starting with a digit — axis labels, table rows, figure data.
			// Exception: numbered sections like "1. Introduction" (caught by Rule 2).
			if len(line) > 0 && line[0] >= '0' && line[0] <= '9' {
				// Allow "Chapter N" / "Section N" numeric prefixes — handled by Rule 2
				if !numberedSectionRe.MatchString(line) {
					continue
				}
			}

			// Normalise spaced-caps artifact from pdftotext small-caps rendering
			normalised := collapseSpacedCaps(line)

			// Rule 1: known academic heading names (case-insensitive, use normalised)
			if knownHeadings[strings.ToLower(strings.TrimSpace(normalised))] {
				if hasBodyTextAfter(lines, lineIdx) {
					boundaries = append(boundaries, boundary{pageIdx: pageIdx, heading: normalised, level: 2})
					continue
				}
			}

			// Rule 2: numbered sections — "1 Introduction", "3.2 Method", "Chapter 3"
			// Guards: max 10 words, max 80 chars, no trailing TOC dots, no mid-sentence period.
			if numberedSectionRe.MatchString(normalised) &&
				len(normalised) <= 80 &&
				wordCount <= 10 &&
				!strings.Contains(normalised, ". .") &&
				!strings.HasSuffix(normalised, ".") &&
				!strings.Contains(normalised, "...") {
				level := 1
				dots := strings.Count(normalised[:strings.IndexAny(normalised, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")], ".")
				if dots >= 2 {
					level = 3
				} else if dots == 1 {
					level = 2
				}
				boundaries = append(boundaries, boundary{pageIdx: pageIdx, heading: normalised, level: level})
				continue
			}

			// Rule 3: ALL CAPS short line — only when followed by real body text
			// Extra guard: must have at least 2 words to avoid lone label hits
			if allCapsRe.MatchString(normalised) && wordCount >= 2 && hasBodyTextAfter(lines, lineIdx) {
				boundaries = append(boundaries, boundary{pageIdx: pageIdx, heading: normalised, level: 2})
			}
		}
	}

	if len(boundaries) < 2 {
		return nil
	}

	// Build sections from boundary pairs
	sections := make([]PDFSection, 0, len(boundaries))
	for i, b := range boundaries {
		endPageIdx := len(pages) - 1
		if i+1 < len(boundaries) {
			endPageIdx = boundaries[i+1].pageIdx
		}

		var sb strings.Builder
		for pi := b.pageIdx; pi <= endPageIdx && pi < len(pages); pi++ {
			sb.WriteString(pages[pi].Text)
			sb.WriteString("\n")
		}

		sections = append(sections, PDFSection{
			Heading:   b.heading,
			Level:     b.level,
			PageStart: pages[b.pageIdx].PageNumber,
			PageEnd:   pages[endPageIdx].PageNumber,
			Content:   sb.String(),
			Strategy:  "heuristic",
		})
	}
	return sections
}

// hasBodyTextAfter returns true if any of the next 5 lines after lineIdx
// contain more than 30 characters (paragraph-length body text).
func hasBodyTextAfter(lines []string, lineIdx int) bool {
	checked := 0
	for i := lineIdx + 1; i < len(lines) && checked < 5; i++ {
		l := strings.TrimSpace(lines[i])
		if l == "" {
			continue
		}
		if len(l) > 30 {
			return true
		}
		checked++
	}
	return false
}

// buildPageRangeChunks implements Strategy C: equal-size page-range fallback.
func buildPageRangeChunks(pages []pageText, pagesPerChunk int) []PDFSection {
	if len(pages) == 0 {
		return nil
	}

	var sections []PDFSection
	for start := 0; start < len(pages); start += pagesPerChunk {
		end := start + pagesPerChunk - 1
		if end >= len(pages) {
			end = len(pages) - 1
		}

		var sb strings.Builder
		for i := start; i <= end; i++ {
			sb.WriteString(pages[i].Text)
			sb.WriteString("\n")
		}

		heading := fmt.Sprintf("Pages %d–%d", pages[start].PageNumber, pages[end].PageNumber)
		sections = append(sections, PDFSection{
			Heading:   heading,
			Level:     1,
			PageStart: pages[start].PageNumber,
			PageEnd:   pages[end].PageNumber,
			Content:   sb.String(),
			Strategy:  "page-range",
		})
	}
	return sections
}

// pdfObjectString safely converts a *core.PdfObjectString to a plain Go string.
// Returns empty string when the pointer is nil.
func pdfObjectString(obj *core.PdfObjectString) string {
	if obj == nil {
		return ""
	}
	return strings.TrimSpace(obj.String())
}
