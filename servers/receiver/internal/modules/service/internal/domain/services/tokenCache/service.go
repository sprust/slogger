package tokenCache

import (
	"sync"
	"time"
)

const DefaultTtl = 30 * time.Second

var once sync.Once
var instance *Cache

type entry struct {
	serviceId int
	expiresAt time.Time
}

type Cache struct {
	ttl   time.Duration
	now   func() time.Time
	mu    sync.RWMutex
	items map[string]entry
}

func Get() *Cache {
	once.Do(func() {
		instance = New(DefaultTtl)
	})

	return instance
}

func New(ttl time.Duration) *Cache {
	return &Cache{
		ttl:   ttl,
		now:   time.Now,
		items: make(map[string]entry),
	}
}

func (c *Cache) Find(token string) (int, bool) {
	now := c.now()

	c.mu.RLock()
	item, exists := c.items[token]
	c.mu.RUnlock()

	if !exists {
		return 0, false
	}

	if !now.Before(item.expiresAt) {
		c.mu.Lock()
		if current, ok := c.items[token]; ok && !now.Before(current.expiresAt) {
			delete(c.items, token)
		}
		c.mu.Unlock()

		return 0, false
	}

	return item.serviceId, true
}

func (c *Cache) Set(token string, serviceId int) {
	now := c.now()

	c.mu.Lock()
	defer c.mu.Unlock()

	for key, item := range c.items {
		if !now.Before(item.expiresAt) {
			delete(c.items, key)
		}
	}

	c.items[token] = entry{
		serviceId: serviceId,
		expiresAt: now.Add(c.ttl),
	}
}
