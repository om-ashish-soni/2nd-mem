package agent

import (
	"bufio"
	"strings"
)

const (
	maxWordsPerChunk = 5000
	minWordsPerChunk = 1000
)

// ChunkResult represents a chunk of content with metadata
type ChunkResult struct {
	Content     string
	WordCount   int
	ChunkIndex  int
	TotalChunks int
}

// ChunkContent splits large content into manageable chunks at semantic boundaries
func ChunkContent(content string) []ChunkResult {
	words := strings.Fields(content)
	if len(words) <= maxWordsPerChunk {
		return []ChunkResult{{
			Content:     content,
			WordCount:   len(words),
			ChunkIndex:  0,
			TotalChunks: 1,
		}}
	}

	var chunks []ChunkResult
	totalWords := len(words)
	numChunks := (totalWords + maxWordsPerChunk - 1) / maxWordsPerChunk

	for i := 0; i < numChunks; i++ {
		start := i * maxWordsPerChunk
		end := start + maxWordsPerChunk
		if end > totalWords {
			end = totalWords
		}

		chunkWords := words[start:end]
		content := strings.Join(chunkWords, " ")

		chunks = append(chunks, ChunkResult{
			Content:     content,
			WordCount:   len(chunkWords),
			ChunkIndex:  i,
			TotalChunks: numChunks,
		})
	}

	return chunks
}

// ChunkAtBoundaries splits content at markdown section boundaries
func ChunkAtBoundaries(content string, maxWords int) []ChunkResult {
	words := strings.Fields(content)
	if len(words) <= maxWords {
		return []ChunkResult{{
			Content:     content,
			WordCount:   len(words),
			ChunkIndex:  0,
			TotalChunks: 1,
		}}
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	var chunks []ChunkResult
	var currentChunk strings.Builder
	currentWords := 0
	chunkIndex := 0

	for _, line := range lines {
		lineWords := len(strings.Fields(line))

		if currentWords+lineWords > maxWords && currentWords > minWordsPerChunk {
			chunks = append(chunks, ChunkResult{
				Content:     currentChunk.String(),
				WordCount:   currentWords,
				ChunkIndex:  chunkIndex,
				TotalChunks: 0,
			})
			chunkIndex++
			currentChunk.Reset()
			currentWords = 0
		}

		currentChunk.WriteString(line + "\n")
		currentWords += lineWords
	}

	if currentChunk.Len() > 0 {
		chunks = append(chunks, ChunkResult{
			Content:     currentChunk.String(),
			WordCount:   currentWords,
			ChunkIndex:  chunkIndex,
			TotalChunks: 0,
		})
	}

	for i := range chunks {
		chunks[i].TotalChunks = len(chunks)
	}

	return chunks
}

// ShouldChunk checks if content exceeds the word limit
func ShouldChunk(content string) bool {
	return len(strings.Fields(content)) > maxWordsPerChunk
}
