package pokecache

type Cache struct {
	cache map[string][]byte
}

// Initializes its map and return it. 
// A map's zero value is nil. 
// you can read from a nil map but not write to it.
func NewCache() *Cache {
	return &Cache {
		cache: make(map[string][]byte),
	}
}

// Adding an existing key should replace its value.
func (c *Cache) Add(key string, val []byte) {
	c.cache[key] = val
}

// Return the stored bytes and true when the key exists, or nil and false when it doesn't.
// map will return nil for value if it's not found
func (c *Cache) Get(key string) ([]byte, bool) {
	value, ok := c.cache[key]
	return value, ok
}
