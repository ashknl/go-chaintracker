package cache

import (
	"sync"
	"time"
)

type Cache struct {
	items map[string]time.Time
	mu    sync.Mutex
}

func NewCache() *Cache {
	c := &Cache{
		items: make(map[string]time.Time),
	}
	go c.cleanup()
	return c
}

func (c *Cache) Add(key string, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = time.Now().Add(ttl)
}

func (c *Cache) Exists(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	expiration, exists := c.items[key]
	if !exists {
		return false
	}
	if time.Now().After(expiration) {
		delete(c.items, key)
		return false
	}
	return true
}

func (c *Cache) cleanup() {
	for {
		time.Sleep(1 * time.Minute)
		c.mu.Lock()
		for key, expiration := range c.items {
			if time.Now().After(expiration) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}
