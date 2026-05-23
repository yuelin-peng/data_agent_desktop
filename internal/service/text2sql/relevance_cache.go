package text2sql

import (
	"sync"
	"time"
)

// RelevanceCacheEntry stores relevance assessment results for a single question
type RelevanceCacheEntry struct {
	Tables    []string
	CreatedAt time.Time
}

// RelevanceCache provides exact-match caching for relevance assessment results.
// The cache key is "{schemaHash}:{question}".
// Cache is invalidated when the schema hash changes (topology rebuilt).
type RelevanceCache struct {
	entries map[string]*RelevanceCacheEntry
	mu      sync.RWMutex
}

// NewRelevanceCache creates a new empty relevance cache
func NewRelevanceCache() *RelevanceCache {
	return &RelevanceCache{
		entries: make(map[string]*RelevanceCacheEntry),
	}
}

// Get looks up cached relevance results for a question and schema hash.
// Returns nil if no cached entry exists.
func (c *RelevanceCache) Get(schemaHash string, question string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := schemaHash + ":" + question
	entry, ok := c.entries[key]
	if !ok {
		return nil
	}

	return entry.Tables
}

// Set stores relevance results for a question and schema hash.
func (c *RelevanceCache) Set(schemaHash string, question string, tables []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := schemaHash + ":" + question
	c.entries[key] = &RelevanceCacheEntry{
		Tables:    tables,
		CreatedAt: time.Now(),
	}
}

// Clear removes all cached entries. Called when topology is rebuilt.
func (c *RelevanceCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*RelevanceCacheEntry)
}
