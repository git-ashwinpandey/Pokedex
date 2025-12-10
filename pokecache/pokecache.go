package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	value []byte
}

type Cache struct {
	mu sync.Mutex
	cacheMap map[string]cacheEntry
	interval time.Duration
}

// Creates a new Cache with the specified expiration interval
func NewCache(interval time.Duration) Cache {
	c := Cache{
		cacheMap: make(map[string]cacheEntry),
		interval: interval,
	}
	go c.reapLoop()
	return c
}

// Adds a new entry to the cache
func (c *Cache) Add(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cacheMap[key] = cacheEntry{
		createdAt: time.Now(),
		value: value,
	}
}

// Retrieves an entry from the cache
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.cacheMap[key]
	if !exists {
		return nil, false
	}
	return entry.value, true
}

// Periodically removes expired entries from the cache
func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)

	for range ticker.C {
		c.reap()
	}
}

// Removes expired entries from the cache
func (c *Cache) reap() {
	c.mu.Lock()
	defer c.mu.Unlock()

	timeLimit := time.Now().Add(-c.interval)

	for key, entry := range c.cacheMap {
		if entry.createdAt.Before(timeLimit) {
			delete(c.cacheMap, key)
		}
	}
}