package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	data map[string]cacheEntry
	mu   sync.RWMutex
}

func NewCache(interval time.Duration) *Cache {
	data := map[string]cacheEntry{}
	cache := &Cache{
		data: data,
		mu:   sync.RWMutex{},
	}

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			cache.mu.Lock()
			for key, data := range cache.data {
				if time.Now().After(data.createdAt.Add(interval)) {
					delete(cache.data, key)
				}
			}
			cache.mu.Unlock()
		}
	}()
	return cache
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	entry, ok := c.data[key]
	c.mu.RUnlock()
	return entry.val, ok
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	owned := make([]byte, len(val))
	copy(owned, val)
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       owned,
	}
	c.mu.Unlock()
}
