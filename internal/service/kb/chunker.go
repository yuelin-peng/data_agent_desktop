package kb

import (
	"strings"
)

// Chunker splits documents into manageable chunks
type Chunker struct {
	chunkSize int
}

// NewChunker creates a new document chunker
func NewChunker() *Chunker {
	return &Chunker{chunkSize: 1000}
}

// Chunk splits text into chunks
func (c *Chunker) Chunk(text string) []string {
	var chunks []string
	words := strings.Fields(text)
	var currentChunk []string
	currentSize := 0
	
	for _, word := range words {
		currentChunk = append(currentChunk, word)
		currentSize += len(word) + 1
		
		if currentSize >= c.chunkSize {
			chunks = append(chunks, strings.Join(currentChunk, " "))
			currentChunk = nil
			currentSize = 0
		}
	}
	
	if len(currentChunk) > 0 {
		chunks = append(chunks, strings.Join(currentChunk, " "))
	}
	
	return chunks
}

// ExtractKeywords extracts keywords from text
func (c *Chunker) ExtractKeywords(text string) []string {
	// Simple keyword extraction
	words := strings.Fields(strings.ToLower(text))
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
	}
	
	var keywords []string
	seen := make(map[string]bool)
	for _, word := range words {
		word = strings.Trim(word, ".,;:!?()[]{}\"'")
		if len(word) > 3 && !stopWords[word] && !seen[word] {
			keywords = append(keywords, word)
			seen[word] = true
		}
	}
	
	return keywords
}
