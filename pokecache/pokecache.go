package pokecache

import (
	"time"
	"sync"
)

type CacheEntry struct {
	createdAt 	time.Time
	val 		[]byte
}

type Cache struct {
	cache map[string]CacheEntry
	mu	  sync.Mutex
}

// Initializes its map and return it. 
// A map's zero value is nil. 
// you can read from a nil map but not write to it.
func NewCache(interval time.Duration) *Cache {
	c := &Cache {
		cache: make(map[string]CacheEntry),
	}

	go c.reapLoop(interval)

	return c
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cache {
			if time.Since(entry.createdAt) > interval {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}

// Adding an existing key should replace its value.
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	ce := CacheEntry{
		createdAt: time.Now(),
		val: val,
	}
	
	c.cache[key] = ce
}

// Return the stored bytes and true when the key exists, or nil and false when it doesn't.
// map will return nil for value if it's not found
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	value, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	return value.val, true
}
