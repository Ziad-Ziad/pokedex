package pokecache

import (
	"sync"
	"time"
)

// cacheEntry holds a cached value and the time it was stored.
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

// Cache is a thread-safe in-memory key-value store with automatic expiry.
type Cache struct {
	cache map[string]cacheEntry
	mu    sync.Mutex
}

// NewCache creates a new Cache and starts a background goroutine
// that removes entries older than interval.
func NewCache(interval time.Duration) *Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
	}

	go c.reapLoop(interval)

	return &c
}

// Add stores a value under the given key with the current timestamp.
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

// Get retrieves a value by key. Returns the value and true if found, nil and false otherwise.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.cache[key]
	if !exists {
		return nil, false
	}

	return entry.val, true
}

// reapLoop runs on a ticker and deletes cache entries that have exceeded the interval.
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for time := range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cache {
			if time.Sub(entry.createdAt) > interval {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}