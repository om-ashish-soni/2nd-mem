# LORE-PDF | Structured PDF Ingestion

**Type:** Epic
**Priority:** P1
**Status:** To Do
**Target:** v0.4
**Depends on:** LORE-GRAPH stable (v0.3)
**Author:** Engineering

---

## Vision

> A `.txt` file is a flat string.
> A PDF is a document — it has a title, an author, chapters, sections, page numbers.
> We should ingest it like a document, not a wall of text.

PDF support exists today but it is a stub. `parsers.ParsePDF()` returns one giant
text blob and drops it into the same word-count chunker designed for short notes.
For any PDF over 30 pages this produces wrong classifications, disconnected chunks,
and a KB littered with `[Chunk 4/17 of pdf]` entries with zero context.

This epic introduces a **structure-aware PDF ingestion pipeline**: a smart extractor
that understands document anatomy, LLM calls that distill — not dump — each section,
and a KB output that makes PDF knowledge queryable at section granularity.

---

## Why Current Code Breaks — Exact Failure Points

Before designing anything, be precise about what is broken and where.

### Failure 1 — `ParsePDF` erases document structure (`parsers/pdf.go:12`)

```go
// Current: every page appended to one string — all structure gone
for i := 1; i <= numPages; i++ {
    text += pageText + "\n"
}
return text, nil
```

A 200-page distributed systems textbook becomes a 120,000-word string.
Chapter titles, section headings, page numbers — gone.
The downstream pipeline has no idea it is looking at chapter 7 vs the bibliography.

### Failure 2 — Generic word-count chunker applied to documents (`agent/ingest.go:65`)

```go
if ShouldChunk(content) {  // >5000 words
    return ingestChunked(content, sourceType, ...)
}
```

`ingestChunked` splits at word count boundaries — it has no concept of section
boundaries. For a 300-page book:
- Chunk 1: title page + dedication + first 3 pages of chapter 1
- Chunk 2: middle of chapter 1 crossing into chapter 2 — no coherent topic
- Each chunk classified independently → same book scattered across `/engineering/`,
  `/ai-ml/`, `/research/` with no shared parent, no navigation between them

### Failure 3 — Classification prompt receives garbage (`agent/ingest.go:222`)

`classifyContent` is called per-chunk. For a 300-page book, chunk 1 is often the
table of contents — a list of chapter titles with no body text. The LLM classifies
this as `/productivity/` because it looks like a structured todo list. Remaining
chunks get independently classified with zero knowledge of the parent document.

### Failure 4 — Storing raw extracted text wastes KB space and degrades agent reads

The current `ingestSingle` path at `agent/ingest.go:113` calls `formatContent`
at line 351, which wraps raw content in a template and writes it to disk.

For a PDF chapter this means storing raw paragraph-by-paragraph extraction —
garbled column layouts, repeated headers/footers, footnote text interleaved with
body, image captions with no context. This is noise, not knowledge. Agents querying
it get worse answers than they would from a clean LLM distillation.

### Failure 5 — Dedup is blind to large documents (`agent/dedup.go:162`)

```go
checkOverlap(content1, content2, llm)
// truncates BOTH inputs to 2000 chars before the LLM call
```

For a 200-page PDF, 2000 chars is the first two pages. Re-ingest the same book
with different front matter (updated edition, different PDF generator) — SHA256
differs, semantic check sees only the preface, misses the match entirely.

### Failure 6 — Source provenance is lost forever (`cmd/ingest.go:71`)

```go
sourceType = "pdf"
```

Every chunk from every PDF becomes `**Source:** pdf`. Six months later you cannot
tell which KB entry came from which book, which chapter, or which page range. There
is no way to verify a claim against the original document.

### Failure 7 — Cross-reference search uses only first 3000 chars (`agent/crossref.go:45`)

```go
content[:min(len(content), 3000)]  // passed to IdentifyRelatedFiles LLM prompt
```

Chapter 12 of a machine learning textbook (on reinforcement learning) will find
zero cross-references to your existing RL notes because the first 3000 chars are
the chapter header and a one-page introduction — the actual content starts later.

---

## Core Design Decisions

### Decision 1 — PDF becomes a directory, not a single file

```
secondmem ingest attention-is-all-you-need.pdf

Result in KB:
  ~/.secondmem/knowledge/research/
    attention-is-all-you-need/
      hierarchy.md           ← auto-generated index
      overview.md            ← title, authors, abstract, reading guide
      introduction.md        ← section 1 (pages 1-3)
      model-architecture.md  ← section 3 (pages 8-14) — the core
      experiments.md         ← section 4 (pages 15-19)
      results.md             ← section 5 (pages 20-24)
      conclusion.md          ← section 6 (pages 25-27)
```

Each section is its own KB file — independently queryable by `secondmem ask`.
The parent directory with `overview.md` ties them together.

### Decision 2 — Store distillation, not raw text

Raw PDF extraction is NEVER written to `.md` files.

The LLM reads each section and writes structured knowledge:
- The section's central argument (2-3 sentences)
- Key claims and findings as bullet points
- Specific data points and numbers (with page reference)
- Important direct quotes (attributed with page number)
- How this section connects to adjacent sections

This keeps `.md` files agent-readable and within size limits, and produces higher
quality answers from `secondmem ask` than raw text ever would.

### Decision 3 — Structure-aware chunking over word-count chunking

Best chunk boundary = the PDF's own section headings.

```
Detection priority (first success wins):
  A. PDF outline/bookmark tree  → sections from embedded TOC (most reliable)
  B. Text-based heuristics      → numbered sections, ALL CAPS headings, known patterns
  C. Page-range fallback        → N pages per chunk (configurable, default 20)
```

Strategy C is never suppressed — it is the universal fallback. A PDF with zero
detectable structure still gets chunked into manageable, page-aligned units.

### Decision 4 — One focused LLM call per section

Not one giant call for the whole document.
A 20-section paper = 21 LLM calls (20 sections + 1 overview).
Each call has full context: document title, section position, adjacent section names.
Higher quality output, easier to retry on failure, progress is partially persisted
if the process is interrupted.

### Decision 5 — Two extraction backends; pdftotext preferred

```
Primary:  pdftotext (poppler CLI) — best quality, handles complex layouts,
                                    multi-column, preserves paragraph structure
Fallback: pdfcpu (pure Go)       — always available, lower quality on complex layouts
```

`pdftotext` not installed → show install hint, fall back to `pdfcpu`, proceed.
Do not block the user on a missing system tool.

### Decision 6 — Routing by document size

Not all PDFs need the full pipeline. A 5-page paper should not require 6 LLM calls.

```
TINY   (<30 pages OR <5000 words estimated)
  → ParsePDF (existing) → single IngestWithOptions call
  → zero change from current behavior

MEDIUM (30–150 pages)
  → ParsePDFStructured → one IngestWithOptions call per section
  → sections carry document context in classification prompt

LARGE  (150+ pages)
  → ParsePDFStructured → document record ingested first
  → then each chapter ingested as linked child entry
  → document-level dedup check before any LLM work starts
```

Thresholds configurable in `config.toml` under `[pdf]`.

---

## Full Ingestion Flow

```
secondmem ingest paper.pdf
          │
          ▓▓▓ PHASE 1 — PROBE + ROUTE
          │
          ▼
1.  probeDocument() — fast: reads metadata + page count only, no full extraction
    → returns: NumPages, EstimatedWords (pages × 250 heuristic), Title, Author
    → routes: TINY | MEDIUM | LARGE

2.  TINY path: existing pipeline → ParsePDF → IngestWithOptions
    (stops here — no further phases)
          │
          ▓▓▓ PHASE 2 — EXTRACT (MEDIUM + LARGE only)
          │
          ▼
3.  Detect pdftotext availability → use if present, else pdfcpu fallback
    If pdftotext missing: show install hint, confirm fallback proceed

4.  Extract per-page text → []PageText{PageNumber, Text, WordCount}
    Extract metadata: Title, Author, Subject

5.  Detect scanned PDF:
    avgWordsPerPage < 10  →  abort with message:
    "This PDF appears to be scanned (image-only).
     Run: ocrmypdf input.pdf output-ocr.pdf  then re-ingest.
     OR:  secondmem ingest --ocr input.pdf  (v2 feature, coming soon)"
          │
          ▓▓▓ PHASE 3 — STRUCTURE DETECTION
          │
          ▼
6.  Try Strategy A: read PDF outline/bookmark tree (pdfReader.GetOutlineTree())
    If ≥ 2 entries → build sections from TOC page ranges

7.  Try Strategy B (if A yielded < 2):
    Scan each page for heading patterns:
      - Numbered:      "1. Introduction", "2.1 Background", "3.1.2 Sub-section"
      - ALL CAPS:      "INTRODUCTION", "METHODOLOGY", "RELATED WORK"
      - Known names:   abstract, introduction, related work, methodology,
                       results, discussion, conclusion, references, appendix
      - Visual short:  line < 80 chars at page top, followed by paragraph break

8.  If Strategy B yielded < 3 headings → Strategy C: split by PagesPerChunk (default 20)

9.  Print detected structure:
    "Detected 8 sections — chunking by structure (Strategy B)"
    "  overview         abstract + metadata
       introduction     pages 1-3    ~1,200 words
       background       pages 4-7    ~2,800 words
       model-arch       pages 8-14   ~4,100 words  ← will be split (>5000 words)
       experiments      pages 15-19  ~3,200 words
       results          pages 20-24  ~2,900 words
       conclusion       pages 25-27  ~1,100 words
     Total LLM calls: 9  (8 sections + 1 overview)"
          │
          ▓▓▓ PHASE 4 — COST ESTIMATE + CONFIRM
          │
          ▼
10. Print cost estimate:
    "Estimated LLM calls: 9
     Estimated tokens:    ~36,000 input / ~18,000 output

     Estimated cost by provider:
       GitHub Copilot:    $0.00  (subscription)
       Groq free:         $0.00  (within daily limit)
       Anthropic Haiku:  ~$0.01
       OpenAI gpt-4o:    ~$0.18

     Proceed? [Y/n]:"
          │
          ▓▓▓ PHASE 5 — DOCUMENT-LEVEL DEDUP  (LARGE only)
          │
          ▼
11. SHA256 of full extracted text
    Check ~/.secondmem/logs/pdf-ingested.log
    Match found → print "PDF already ingested on 2026-03-15 (use --force to override)"
    No match → continue
          │
          ▓▓▓ PHASE 6 — LLM ORCHESTRATION
          │
          ▼
12. For LARGE: ingest document record first (metadata + generated TOC links)

13. For each section, sequentially:
    a. Build enriched prompt (document title + section position + adjacent section names)
    b. LLM call → structured distillation (KeyArgument, MainPoints, DataPoints, Quotes)
    c. Write section .md file immediately (partial progress persisted on interruption)
    d. Upsert SQLite node (LORE-GRAPH-003)
    e. Update progress: "[████████░░░░░░░░] 53%  Documenting: model-architecture..."

14. Generate overview after all sections complete

15. Add bidirectional cross-references between sections (adjacent + semantically related)
          │
          ▓▓▓ PHASE 7 — KB WRITE + CLEANUP
          │
          ▼
16. Classify document into topic directory via LLM (using overview content)
    Create: ~/.secondmem/knowledge/<topic>/<document-name>/

17. Write all section .md files into directory

18. Regenerate hierarchy.md for directory and parent (LORE-GRAPH-005)

19. Record in ~/.secondmem/logs/pdf-ingested.log

20. Clean up temp extraction files

21. Print summary:
    "✓ Ingested: attention-is-all-you-need.pdf
       Pages: 15 | Sections: 8 | .md files: 9
       Location: ~/.secondmem/knowledge/research/attention-is-all-you-need/
       LLM calls: 9 | Time: 38s

     Try:
       secondmem ask 'what is the attention mechanism?'
       secondmem ask 'what were the transformer results on WMT 2014?'"
```

---

## LLM Prompts

### Section Documentation Prompt

```
SYSTEM (from skill.md + INGEST mode):
You are documenting a PDF section for an agent knowledge base.
Agents — not humans — will read this to answer questions.
Write dense, structured, precise markdown. Never reproduce source text verbatim.

USER:
PDF: {title}
Authors: {authors}
Section: {section_title}  (section {n} of {total})
Pages: {start_page}–{end_page}
Previous section: {prev_title}
Next section: {next_title}

Document this section. Return JSON:
{
  "key_argument": "2-3 sentences: what is this section arguing or presenting?",
  "main_points": ["specific claim or finding", ...],   // 5-10 bullets
  "data_points": ["specific stat with page ref", ...], // numbers, measurements
  "quotes": [{"text": "...", "page": N}],              // 1-3 direct quotes
  "connects_to": ["next section title", "..."],        // how it links forward
  "filename": "kebab-case-title.md"
}

Section text:
{section_text}
```

### Overview Prompt

```
USER:
PDF: {filename}
Title: {title}
Authors: {authors}
Pages: {page_count}
Sections: {section_list_with_one_line_summaries}

Return JSON:
{
  "what_this_is": "2-3 sentences: what is this, why does it exist",
  "core_argument": "2-4 sentences: central claim or contribution",
  "key_findings": ["finding 1", ...],     // 5-8 most important findings
  "reading_guide": [
    {"question": "to understand X", "section": "section-filename.md"},
    ...
  ],
  "doc_type": "research paper|book|report|manual|other",
  "target_directory": "one of: /ai-ml/ /startups/ /engineering/ /productivity/ /mental-models/ /people-insights/ /research/ /business/ /personal/"
}
```

---

## Example KB Output — "Attention Is All You Need"

`overview.md`:
```markdown
# Attention Is All You Need

**Authors:** Vaswani, Shazeer, Parmar et al. (Google Brain / Research)
**Pages:** 15
**Source:** pdf:attention-is-all-you-need
**Ingested:** 2026-04-05
**Type:** Research paper
**Tags:** transformers, attention, nlp, sequence-to-sequence

---

## What This Is
Foundational 2017 paper introducing the Transformer architecture.
Proposes replacing recurrent and convolutional networks with attention
mechanisms alone for sequence transduction tasks.

## Core Argument
Self-attention without recurrence or convolution achieves state-of-the-art
performance on machine translation with significantly faster training via
full parallelization.

## Key Findings
- Transformer (big) achieves 28.4 BLEU on WMT 2014 EN-DE — best at time of publication
- Trains in 12 hours on 8 P100 GPUs vs days for recurrent models
- Multi-head attention allows attending to different representation subspaces
- Positional encodings replace recurrence for sequence order
- Base model: encoder + decoder, each 6 layers

## Reading Guide
- To understand the architecture → [model-architecture.md](./model-architecture.md)
- For the math behind attention → [model-architecture.md](./model-architecture.md)
- For training details → [experiments.md](./experiments.md)
- For benchmark results → [results.md](./results.md)

## Contents
- [Introduction](./introduction.md) — motivation, prior work limitations
- [Model Architecture](./model-architecture.md) — encoder, decoder, attention mechanism
- [Experiments](./experiments.md) — training setup, regularization, hyperparameters
- [Results](./results.md) — BLEU scores, training cost comparison, model variations
- [Conclusion](./conclusion.md) — summary, future work directions

---

## Related
```

`model-architecture.md`:
```markdown
# Model Architecture

**Topic:** /research/
**Source:** pdf:attention-is-all-you-need:model-architecture
**Pages:** 8–14
**Position:** Section 3 of 7
**Ingested:** 2026-04-05

---

## Key Argument
The Transformer is an encoder-decoder model relying entirely on attention
mechanisms, eliminating recurrence. The encoder maps input sequences to
continuous representations; the decoder generates outputs one token at a time.

## Main Points
- Encoder: 6 identical layers, each with multi-head self-attention + feed-forward sub-layers
- Decoder: 6 layers with masked self-attention to prevent attending to future positions
- Multi-head attention: h=8 heads, d_model=512, d_k=d_v=64
- Position-wise FFN: two linear layers with ReLU, d_ff=2048
- Positional encoding: sine/cosine functions added to embeddings (not learned)
- Residual connections + layer norm around every sub-layer

## Data Points
- d_model = 512 for base model (p. 9)
- d_model = 1024 for big model (p. 9)
- Total parameters: 65M (base), 213M (big) (p. 9)
- Attention complexity: O(n²·d) vs O(n·d²) for recurrent (p. 11)

## Notable Quotes
- "An attention function can be described as mapping a query and a set of
   key-value pairs to an output." (p. 8)

---

## Related
- [overview.md](./overview.md) — parent document record
- [experiments.md](./experiments.md) — training details for this architecture
```

---

## Stories

---

### LORE-PDF-001 | Structured PDF Extractor

**Type:** Story
**Priority:** P0 (within epic)
**Estimate:** 5h

#### Description

Add `ParsePDFStructured()` and supporting types to `parsers/pdf.go`.
Existing `ParsePDF()` at `parsers/pdf.go:12` stays **completely unchanged**.

#### New types

```go
// parsers/pdf.go — add after line 50

type PDFDocument struct {
    Title     string
    Author    string
    Subject   string
    NumPages  int
    Sections  []PDFSection
}

type PDFSection struct {
    Heading    string  // empty string if Strategy C (page-range fallback)
    Level      int     // 1=chapter, 2=section, 3=subsection
    PageStart  int
    PageEnd    int
    Content    string
    WordCount  int
    Strategy   string  // "outline" | "heuristic" | "page-range"
}
```

#### New functions

```go
// ParsePDFStructured extracts text with structural awareness.
// Strategies attempted in order: TOC outline → text heuristics → page-range.
// Falls back gracefully at each stage. Existing ParsePDF() untouched.
func ParsePDFStructured(filePath string) (*PDFDocument, error)

// probeDocument is a fast pre-scan: reads metadata + page count only.
// Does NOT extract text. Used for routing before committing to full extraction.
func ProbeDocument(filePath string) (*PDFProbe, error)

type PDFProbe struct {
    NumPages       int
    EstimatedWords int    // NumPages * 250 heuristic
    Title          string
    Author         string
    IsLikelyScanned bool  // avgWordsPerPage < 10 on sample of first 5 pages
}
```

#### Strategy implementation

**Strategy A — PDF outline tree** (pdfReader.GetOutlineTree()):
- If outline non-nil and has ≥ 2 entries → build sections from outline
- Map each outline entry to a page range using consecutive entry page numbers
- Extract text for each page range using `extractor.New(page).ExtractText()`

**Strategy B — Text heuristics** (per-page scan):
```go
var knownHeadings = []string{
    "abstract", "introduction", "background", "related work",
    "motivation", "problem statement", "methodology", "method",
    "approach", "model", "architecture", "implementation",
    "experiments", "experimental setup", "evaluation",
    "results", "discussion", "analysis", "conclusion",
    "future work", "references", "appendix", "acknowledgements",
}

// heading detection rules (all must match for a line to qualify):
//   len(line) < 80 chars
//   AND (ALL CAPS, OR matches knownHeadings list, OR matches "^\d+\.?\d*\s+\w")
//   AND followed by ≥ 3 lines of body text
//   AND appears on first 20% of page (requires Y-coordinate via ExtractTextWithStats)
```

**Strategy C — Page-range fallback**:
- Group pages into chunks of `cfg.PDF.PagesPerChunk` (default: 20)
- Heading = `"Pages N–M"`
- Always runs if A and B both yield < 2 sections

#### Acceptance Criteria

- [ ] `ParsePDFStructured()` added to `parsers/pdf.go` after line 50
- [ ] `ParsePDF()` at `parsers/pdf.go:12` unchanged — all existing tests still pass
- [ ] PDF with embedded outline → Strategy A, sections named from outline entries
- [ ] Academic PDF with "1. Introduction" style → Strategy B detected
- [ ] PDF with no headings → Strategy C fallback, sections of `PagesPerChunk` pages
- [ ] `PDFSection.WordCount` computed via `len(strings.Fields(content))`
- [ ] Sections with `WordCount == 0` (blank pages, image-only) silently skipped
- [ ] `PDFDocument.Title` from metadata when available; filename stem when not
- [ ] `ProbeDocument()` does NOT call `ExtractText` — reads metadata only, fast
- [ ] Unit test: PDF with outline → Strategy A
- [ ] Unit test: PDF with "Chapter N" headings → Strategy B
- [ ] Unit test: featureless PDF → Strategy C even sections

---

### LORE-PDF-002 | PDF-Aware Ingestion Dispatch

**Type:** Story
**Priority:** P0 (within epic)
**Depends on:** LORE-PDF-001, LORE-PDF-003

#### Description

Create `agent/ingest_pdf.go` as the PDF-specific agent entry point.
Replace the three-line `.pdf` case in `cmd/ingest.go:71` with a single call to
`agent.IngestPDF()`. All routing and pipeline logic lives in the agent layer.

#### `cmd/ingest.go` change — lines 71–78 (current → new)

```go
// BEFORE:
case ".pdf":
    content, err = parsers.ParsePDF(input)
    if err != nil {
        fmt.Printf("Error parsing PDF: %v\n", err)
        os.Exit(1)
    }
    sourceType = "pdf"
// ... falls through to agent.IngestWithOptions(content, sourceType, opts)

// AFTER:
case ".pdf":
    strategy, _ := cmd.Flags().GetString("pdf-strategy")
    if err := agent.IngestPDF(input, strategy, opts); err != nil {
        fmt.Printf("PDF ingest failed: %v\n", err)
        os.Exit(1)
    }
    fmt.Println("PDF ingest completed successfully")
    return
```

#### New file: `agent/ingest_pdf.go`

```go
package agent

// IngestPDF is the top-level entry point for PDF files.
// It probes the document, selects a strategy, and runs the appropriate pipeline.
// strategy: "auto" | "flat" | "structured" (override; default "auto")
func IngestPDF(filePath, strategy string, opts IngestOptions) error

// ingestTinyPDF: parsers.ParsePDF (existing) → single IngestWithOptions call
// Preserves 100% current behavior for small PDFs
func ingestTinyPDF(filePath string, probe *parsers.PDFProbe, opts IngestOptions) error

// ingestMediumPDF: ParsePDFStructured → one IngestWithOptions per section
func ingestMediumPDF(filePath string, doc *parsers.PDFDocument, opts IngestOptions) error

// ingestLargePDF: ParsePDFStructured → document record → per-chapter ingestion
func ingestLargePDF(filePath string, doc *parsers.PDFDocument, opts IngestOptions) error
```

#### Routing logic in `IngestPDF`

```go
func IngestPDF(filePath, strategy string, opts IngestOptions) error {
    cfg, _ := config.LoadConfig(config.GetConfigPath())

    probe, err := parsers.ProbeDocument(filePath)
    if err != nil {
        return fmt.Errorf("failed to probe PDF: %w", err)
    }

    if probe.IsLikelyScanned {
        fmt.Println("⚠ This PDF appears to be scanned (image-only). ...")
        return nil  // graceful exit, not an error
    }

    effective := strategy
    if effective == "" || effective == "auto" {
        switch {
        case probe.NumPages <= cfg.PDF.TinyMaxPages:
            effective = "flat"
        case probe.NumPages <= cfg.PDF.MediumMaxPages:
            effective = "medium"
        default:
            effective = "large"
        }
    }

    switch effective {
    case "flat":
        return ingestTinyPDF(filePath, probe, opts)
    case "medium", "structured":
        doc, err := parsers.ParsePDFStructured(filePath)
        if err != nil { return err }
        return ingestMediumPDF(filePath, doc, opts)
    case "large":
        doc, err := parsers.ParsePDFStructured(filePath)
        if err != nil { return err }
        return ingestLargePDF(filePath, doc, opts)
    }
    return fmt.Errorf("unknown strategy: %s", effective)
}
```

#### Section ingestion in `ingestMediumPDF`

For each `PDFSection` in `PDFDocument.Sections`:

```go
// 1. Build enriched content with document context prepended
enriched := fmt.Sprintf(
    "[PDF: %s | %s | Pages %d–%d | Section %d of %d]\n\n%s",
    doc.Title, section.Heading,
    section.PageStart, section.PageEnd,
    i+1, len(doc.Sections),
    section.Content,
)

// 2. Structured sourceType for provenance
sourceType := fmt.Sprintf("pdf:%s:%s",
    slugify(doc.Title),
    slugify(section.Heading),
)

// 3. Section > SectionWordLimit → still uses existing ingestChunked()
//    but chunking is now WITHIN one section, not across boundaries
if err := IngestWithOptions(enriched, sourceType, opts); err != nil {
    return fmt.Errorf("failed to ingest section %q: %w", section.Heading, err)
}

fmt.Printf("  Ingesting section %d/%d: %q\n", i+1, len(doc.Sections), section.Heading)
```

#### Document record in `ingestLargePDF`

```go
// 1. Document-level dedup (LORE-PDF-004)
if already, date, _ := checkPDFAlreadyIngested(fullText); already && !opts.Force {
    fmt.Printf("PDF already ingested on %s (use --force to override)\n", date)
    return nil
}

// 2. Ingest document record — metadata + TOC as linked list
docRecord := buildDocumentRecord(doc)  // generates overview markdown with section links
if err := IngestWithOptions(docRecord, "pdf:"+slugify(doc.Title), opts); err != nil {
    return err
}

// 3. Ingest each chapter with back-reference to document record
for i, section := range doc.Sections {
    // ... same as ingestMediumPDF but sourceType includes parent slug
    // and content includes "Parent document: <title>" reference
}

// 4. Write to pdf-ingested.log on full success
recordPDFIngested(fullText, filepath.Base(filePath), doc.NumPages)
```

#### Acceptance Criteria

- [ ] `agent/ingest_pdf.go` created with all functions above
- [ ] `cmd/ingest.go:71` `.pdf` case replaced with `agent.IngestPDF(input, strategy, opts)`
- [ ] Tiny PDFs (≤ `cfg.PDF.TinyMaxPages`): identical behavior to pre-epic — `ParsePDF`
      used, single `IngestWithOptions` call, existing unit tests pass unchanged
- [ ] Medium PDF: each section becomes a separate KB file with `**Source:**`,
      `**Pages:**` in frontmatter
- [ ] Large PDF: `overview.md` created first; each chapter file has `## Related` link
      back to document record
- [ ] Section > `SectionWordLimit` words: passed to existing `ingestChunked()`
      (no new chunking code); chunk labels include section heading context
- [ ] Progress printed per section: `Ingesting section 3/12: "Storage and Retrieval"...`
- [ ] `--force` bypasses document-level dedup
- [ ] Integration test: medium PDF → N KB entries, each with correct sourceType

---

### LORE-PDF-003 | LLM Section Documenter

**Type:** Story
**Priority:** P0 (within epic)
**Depends on:** LORE-PDF-001

#### Description

Replace the "store raw text" model with structured LLM distillation per section.
Each PDF section gets one focused LLM call that extracts knowledge in a structured
JSON format, which is then rendered to the KB file format.

This is the quality multiplier of the entire epic. Without this, we are just
storing prettier garbage.

#### New function: `agent/ingest_pdf.go`

```go
type SectionDoc struct {
    Title       string
    FileName    string    // kebab-case: "model-architecture.md"
    StartPage   int
    EndPage     int
    KeyArgument string
    MainPoints  []string
    DataPoints  []string   // "specific stat — page N" format
    Quotes      []struct {
        Text string
        Page int
    }
    ConnectsTo  []string   // names of logically related sections
}

// documentSection calls LLM to distill one PDF section.
// Returns structured SectionDoc ready to be formatted as .md content.
func documentSection(doc *parsers.PDFDocument, section *parsers.PDFSection,
                     idx int, llm providers.LLMProvider) (*SectionDoc, error)

// formatSectionDoc renders SectionDoc into the KB .md file format
func formatSectionDoc(sd *SectionDoc, docTitle, docSource string) string
```

#### Cost estimation before LLM calls

```go
// printPDFCostEstimate shown before any LLM call is made
func printPDFCostEstimate(numSections int, avgWordsPerSection int) {
    inputTokens := numSections * (avgWordsPerSection/0.75 + 500)  // 500 for prompt overhead
    outputTokens := numSections * 800                              // ~800 tokens per section doc
    // Print table by provider using known per-token prices
}
```

User must confirm (Y/n) before work starts. `--yes` flag skips confirmation.

#### Acceptance Criteria

- [ ] Each section distilled via dedicated LLM call (not raw text stored)
- [ ] Cost estimate printed before any LLM work begins
- [ ] User must confirm unless `--yes` flag passed
- [ ] Section `.md` written to disk immediately after each LLM call completes
      (partial progress preserved on Ctrl+C)
- [ ] 3 retries with exponential backoff on LLM call failure
- [ ] Failed section: warn and skip, continue with remaining sections
- [ ] Progress bar: `[████████░░] 53%  Documenting: model-architecture...`
- [ ] `formatSectionDoc` output passes all existing KB file format conventions
      (same header format as `formatContent` at `agent/ingest.go:351`)

---

### LORE-PDF-004 | Document-Level Dedup Log

**Type:** Sub-task
**Priority:** P1
**Parent:** LORE-PDF-002

#### Description

Prevent re-ingesting the same PDF. The existing `CheckDuplicate` at
`agent/dedup.go:21` operates per-chunk — it can catch section-level
similarities but cannot cheaply detect "I already ingested this entire book."

#### Implementation

```go
// agent/ingest_pdf.go

// checkPDFAlreadyIngested computes SHA256 of fullText, checks pdf-ingested.log
// Returns (alreadyIngested bool, originalDate string, err error)
func checkPDFAlreadyIngested(fullText string) (bool, string, error) {
    logPath := filepath.Join(filepath.Dir(config.GetConfigPath()), "logs", "pdf-ingested.log")
    hash := fmt.Sprintf("%x", sha256.Sum256([]byte(fullText)))
    // scan log lines: "<hash> <basename> <pages> <date>"
    // return true + date if hash matches
}

// recordPDFIngested appends one line to pdf-ingested.log
// Called ONLY after all sections successfully ingested
func recordPDFIngested(fullText, basename string, numPages int) error
```

Log format (`~/.secondmem/logs/pdf-ingested.log`):
```
3a7f9b2c... attention-is-all-you-need.pdf 15 2026-04-05
c841e...    designing-data-intensive-applications.pdf 562 2026-04-05
```

Called at top of `ingestMediumPDF` and `ingestLargePDF` before any LLM calls.
Not called for tiny PDFs (single-call path, existing dedup handles it).

#### Acceptance Criteria

- [ ] Log file created on first medium/large PDF ingest at correct path
- [ ] Re-ingesting same PDF (any size): `"PDF already ingested on 2026-03-15 (use --force)"`
      exits cleanly (exit code 0 — not an error)
- [ ] `--force` bypasses check, updates log entry with new date
- [ ] Log file unaffected by `secondmem rebalance` — rebalance must not touch it
- [ ] Entry appended to log ONLY after all sections ingested successfully
      (failed half-ingestion does not poison the log)

---

### LORE-PDF-005 | Config Schema for PDF Settings

**Type:** Sub-task
**Priority:** P1
**Parent:** LORE-PDF-002

#### Description

Add `[pdf]` section to the config struct. All thresholds and defaults are
configurable — no magic numbers in code.

#### Config additions

```toml
[pdf]
tiny_max_pages     = 30    # ≤ this page count → flat pipeline (existing behavior)
medium_max_pages   = 150   # > tiny and ≤ this → structured, no document record
pages_per_chunk    = 20    # Strategy C fallback: pages per chunk when no headings found
section_word_limit = 5000  # sections larger than this still run through word-count chunker
```

Requires adding `PDF PDFConfig` struct to the `Config` struct in `config/` package,
and updating the `switch key` blocks in `cmd/config.go:41` and `cmd/config.go:88`.

#### Acceptance Criteria

- [ ] `[pdf]` section added to config struct with defaults applied on missing values
- [ ] `secondmem config set pdf.tiny_max_pages 50` works
- [ ] `secondmem config get pdf.section_word_limit` works
- [ ] All four keys settable and gettable

---

### LORE-PDF-006 | `--pdf-strategy` Flag

**Type:** Sub-task
**Priority:** P2
**Parent:** LORE-PDF-002

#### Description

Power-user escape hatch. Override automatic routing.

```bash
secondmem ingest book.pdf --pdf-strategy flat        # force existing pipeline
secondmem ingest paper.pdf --pdf-strategy structured # force structured even if <30 pages
secondmem ingest book.pdf --pdf-strategy auto        # default
```

Add `--pdf-strategy` flag in `cmd/ingest.go:256` (`init()` func).
Add `PDFStrategy string` field to `IngestOptions` in `agent/ingest.go:36`.

#### Acceptance Criteria

- [ ] Flag `--pdf-strategy [auto|flat|structured]` accepted
- [ ] `auto` (default): threshold-based routing as designed
- [ ] `flat`: always `ParsePDF()` + single call, no LLM distillation
- [ ] `structured`: always `ParsePDFStructured()` regardless of page count
- [ ] Invalid value: clear error listing valid options

---

### LORE-PDF-007 | Page References in Ask Output

**Type:** Story
**Priority:** P1
**Estimate:** 2h

#### Description

When `secondmem ask` returns answers sourced from PDF sections, include
page references so users can verify claims in the original document.

```bash
secondmem ask "what were the transformer results on WMT 2014?"

Answer:
The Transformer (big) model achieved 28.4 BLEU on WMT 2014 EN-DE...

Sources:
  research/attention-is-all-you-need/results.md       (pages 9–10)
  research/attention-is-all-you-need/experiments.md   (pages 7–8)
```

Page range sourced from `**Pages:**` frontmatter in the `.md` file header,
parsed by the ask path when formatting source citations.

#### Acceptance Criteria

- [ ] Ask output includes `(pages X–Y)` when source has `**Pages:**` frontmatter
- [ ] Works with `--cite` flag (existing flag, `cmd/ask.go:36`)
- [ ] Non-PDF sources unaffected (no pages shown for `.txt`-sourced files)

---

## What Does NOT Change

Equally important — do not modify these:

| Component | File | Reason |
|---|---|---|
| `ParsePDF()` | `parsers/pdf.go:12` | Used for tiny PDFs; must not regress |
| `IngestWithOptions()` | `agent/ingest.go:44` | PDF sections flow through it unchanged |
| `ShouldChunk()` + `ingestChunked()` | `agent/ingest.go:65,93` | Still used for oversized sections |
| `classifyContent()` | `agent/ingest.go:222` | Runs on enriched section content |
| `CheckDuplicate()` | `agent/dedup.go:21` | Still runs per-section |
| `IdentifyRelatedFiles()` | `agent/crossref.go:20` | Still runs per-section |
| `DetectConflicts()` | `agent/conflict.go:24` | Still runs per-section |
| `ingestSingle()` | `agent/ingest.go:113` | Not touched — sections go through it |
| KB `.md` file format | — | PDF section files use the same format |
| `secondmem ask` query path | — | Sections are just KB files |
| `secondmem rebalance` | `agent/rebalance.go:14` | Works on output files, not input |

The PDF pipeline is a **new entry path** that feeds into existing agent machinery.
It replaces nothing — it is an additive layer before `IngestWithOptions`.

---

## File Changes Summary

| File | Type | Change |
|---|---|---|
| `parsers/pdf.go` | Modify | Add `ParsePDFStructured()`, `ProbeDocument()`, `PDFDocument`, `PDFSection`, `PDFProbe` (~180 lines) |
| `agent/ingest_pdf.go` | **New file** | `IngestPDF()`, routing, `ingestTinyPDF/Medium/Large()`, `documentSection()`, `formatSectionDoc()`, dedup log functions (~280 lines) |
| `cmd/ingest.go:71` | Modify | Replace 4-line `.pdf` case with `agent.IngestPDF(input, strategy, opts)` |
| `cmd/ingest.go:256` | Modify | Add `--pdf-strategy` and `--yes` flags |
| `agent/ingest.go:36` | Modify | Add `PDFStrategy string` to `IngestOptions` struct |
| `config/` | Modify | Add `PDF PDFConfig` struct to `Config`, with defaults |
| `cmd/config.go:41,88` | Modify | Add `pdf.*` keys to get/set switch statements |

**No other files modified.** `agent/ingest.go`, `agent/dedup.go`, `agent/crossref.go`,
`agent/conflict.go`, `agent/merge.go`, `agent/rebalance.go` — untouched.

---

## Implementation Order

```
1. LORE-PDF-005  →  config/ — add [pdf] struct (30 min, no risk, needed by all)

2. LORE-PDF-001  →  parsers/pdf.go — ParsePDFStructured() + ProbeDocument()
                    Write unit tests. Validate on 5 real PDFs of different types
                    before touching agent layer.

3. LORE-PDF-004  →  agent/ingest_pdf.go — dedup log functions (pure I/O, no LLM)

4. LORE-PDF-003  →  agent/ingest_pdf.go — documentSection() + formatSectionDoc()
                    Unit test formatSectionDoc output against KB format expectations

5. LORE-PDF-002  →  agent/ingest_pdf.go — IngestPDF() routing + medium/large pipelines
                    cmd/ingest.go modification
                    Integration test: run a real medium PDF end-to-end

6. LORE-PDF-006  →  --pdf-strategy flag (30 min, pure CLI plumbing)

7. LORE-PDF-007  →  page refs in ask output (isolated change to ask formatting)
```

---

## Test Matrix

| PDF Type | Strategy | Expected |
|---|---|---|
| 5-page research paper | auto → flat | Existing `ParsePDF` used, single KB entry |
| Academic paper with numbered sections | auto → medium | Sections detected by Strategy B |
| Book with embedded TOC | auto → large | Sections from outline tree (Strategy A) |
| Report with no clear headings | auto → medium | Strategy C fallback, page-range chunks |
| Scanned document | any | Detected early, clear message, graceful exit |
| Password protected | any | Clear error: "PDF is password protected" |
| Corrupted file | any | Clear error: "PDF could not be read" |
| Re-ingest same PDF | auto | Blocked by dedup log, message shown |
| Re-ingest same PDF with `--force` | auto + force | Proceeds, log entry updated |
| `--pdf-strategy flat` on 400-page book | flat | Existing pipeline regardless of size |

---

## System Dependencies

| Dependency | Purpose | How |
|---|---|---|
| `github.com/unidoc/unipdf/v3` | PDF text + outline extraction | Already in `go.mod` |
| `pdftotext` (poppler CLI) | Higher-quality text extraction | `brew install poppler` / `apt install poppler-utils` |
| `pdfcpu` (Go module) | Pure-Go fallback if pdftotext absent | `go get github.com/pdfcpu/pdfcpu` |

`pdftotext` is optional — secondmem must work without it. When absent, show
install hint and fall back to unidoc/pdfcpu silently.

---

## Open Questions

**Q1: unidoc license**
`unidoc/unipdf/v3` requires a commercial license for production use. The free
tier adds a watermark to output. Confirm licensing status before LORE-PDF-001
starts. If unlicensed: evaluate `pdfcpu` as primary extractor (Apache 2.0,
pure Go) — Strategy B would still work, but Strategy A (outline tree) may require
implementation via `pdfcpu`'s bookmark API rather than unidoc's.

**Q2: Resume interrupted large ingestion**
If `secondmem ingest book.pdf` is killed halfway through chapter 7, should
`secondmem ingest book.pdf` restart or resume? v1 proposal: restart (check which
section `.md` files exist and skip completed ones). Track as LORE-PDF-008 if
full resume logic is needed.

**Q3: ZIP containing PDFs**
Current `parsers/zip.go:21` only processes `.txt` files inside ZIPs. After this
epic, it should route `.pdf` files inside a ZIP through `IngestPDF`. Track as
LORE-PDF-009 — out of scope for v0.4 but a natural follow-on.
