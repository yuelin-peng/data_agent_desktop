package text2sql

import (
	"container/list"
	"sync"
	"time"
)

// RelevanceCacheEntry stores relevance assessment results for a single question
type RelevanceCacheEntry struct {
	Tables    []string
	CreatedAt time.Time
}

// RelevanceCache provides LRU caching with TTL for relevance assessment results.
// The cache key is "{schemaHash}:{question}".
// Cache is invalidated when the schema hash changes (topology rebuilt).
type RelevanceCache struct {
	entries    map[string]*list.Element
	lru        *list.List
	maxEntries int
	ttl        time.Duration
	mu         sync.RWMutex
}

// cacheItem is the internal storage format for cache entries
type cacheItem struct {
	key   string
	entry *RelevanceCacheEntry
}

// NewRelevanceCache creates a new LRU cache with the given max entries and TTL.
func NewRelevanceCache(maxEntries int, ttlSeconds int) *RelevanceCache {
	if maxEntries <= 0 {
		maxEntries = 1000
	}
	if ttlSeconds <= 0 {
		ttlSeconds = 300
	}
	return &RelevanceCache{
		entries:    make(map[string]*list.Element),
		lru:        list.New(),
		maxEntries: maxEntries,
		ttl:        time.Duration(ttlSeconds) * time.Second,
	}
}

// Get looks up cached relevance results for a question and schema hash.
// Returns nil if no cached entry exists or if entry has expired.
func (c *RelevanceCache) Get(schemaHash string, question string) []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := schemaHash + ":" + question
	elem, ok := c.entries[key]
	if !ok {
		return nil
	}

	item := elem.Value.(*cacheItem)
	if time.Since(item.entry.CreatedAt) > c.ttl {
		// Entry expired - remove it
		c.lru.Remove(elem)
		delete(c.entries, key)
		return nil
	}

	// Move to front (most recently used)
	c.lru.MoveToFront(elem)
	return item.entry.Tables
}

// Set stores relevance results for a question and schema hash.
// Evicts oldest entry if cache is at capacity.
func (c *RelevanceCache) Set(schemaHash string, question string, tables []string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := schemaHash + ":" + question

	// If key exists, update and move to front
	if elem, ok := c.entries[key]; ok {
		item := elem.Value.(*cacheItem)
		item.entry = &RelevanceCacheEntry{
			Tables:    tables,
			CreatedAt: time.Now(),
		}
		c.lru.MoveToFront(elem)
		return
	}

	// Evict oldest if at capacity
	if len(c.entries) >= c.maxEntries {
		c.evictOldest()
	}

	// Insert new entry at front
	entry := &RelevanceCacheEntry{
		Tables:    tables,
		CreatedAt: time.Now(),
	}
	item := &cacheItem{key: key, entry: entry}
	elem := c.lru.PushFront(item)
	c.entries[key] = elem
}

// Clear removes all cached entries. Called when topology is rebuilt.
func (c *RelevanceCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*list.Element)
	c.lru.Init()
}

// Len returns the current number of entries in the cache
func (c *RelevanceCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Stats returns cache statistics
func (c *RelevanceCache) Stats() (entries int, maxEntries int, ttlSeconds int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries), c.maxEntries, int(c.ttl.Seconds())
}

func (c *RelevanceCache) evictOldest() {
	elem := c.lru.Back()
	if elem == nil {
		return
	}
	item := elem.Value.(*cacheItem)
	delete(c.entries, item.key)
	c.lru.Remove(elem)
}
