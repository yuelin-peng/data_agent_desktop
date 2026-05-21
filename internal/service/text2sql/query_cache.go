package text2sql

import (
	"crypto/sha256"
	"fmt"
	"sync"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/pkg/events"
)

// CacheEntry represents a cached query result
type CacheEntry struct {
	Result      events.ResultPayload
	SQL         string
	Tables      []string
	CreatedAt   time.Time
	AccessCount int
}

// QueryCache provides LRU caching for query results
type QueryCache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
	maxSize int
}

// NewQueryCache creates a new query cache with the specified max size
func NewQueryCache(maxSize int) *QueryCache {
	if maxSize <= 0 {
		maxSize = 100
	}
	return &QueryCache{
		entries: make(map[string]*CacheEntry),
		maxSize: maxSize,
	}
}

// Get retrieves a cached result by query string and connection info
func (c *QueryCache) Get(connectionString string, query string) (*CacheEntry, bool) {
	key := c.makeKey(connectionString, query)

	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()

	if !ok {
		return nil, false
	}

	c.mu.Lock()
	entry.AccessCount++
	c.mu.Unlock()

	return entry, true
}

// Set stores a result in the cache
func (c *QueryCache) Set(connectionString string, query string, sql string, tables []string, result events.ResultPayload) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Evict oldest if at capacity
	if len(c.entries) >= c.maxSize {
		c.evictOldest()
	}

	key := c.makeKey(connectionString, query)
	c.entries[key] = &CacheEntry{
		Result:    result,
		SQL:       sql,
		Tables:    tables,
		CreatedAt: time.Now(),
	}
}

// Invalidate removes a cached entry
func (c *QueryCache) Invalidate(connectionString string, query string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := c.makeKey(connectionString, query)
	delete(c.entries, key)
}

// Clear removes all cached entries
func (c *QueryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*CacheEntry)
}

// Size returns the number of cached entries
func (c *QueryCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.entries)
}

func (c *QueryCache) makeKey(connectionString string, query string) string {
	h := sha256.New()
	h.Write([]byte(connectionString))
	h.Write([]byte("::"))
	h.Write([]byte(query))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (c *QueryCache) evictOldest() {
	var oldestKey string
	var oldestTime time.Time

	for key, entry := range c.entries {
		if oldestKey == "" || entry.CreatedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.CreatedAt
		}
	}

	if oldestKey != "" {
		delete(c.entries, oldestKey)
	}
}
