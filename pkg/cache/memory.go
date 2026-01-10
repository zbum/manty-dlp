package cache

import (
	"context"
	"fmt"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

type MemoryCache struct {
	cache *gocache.Cache
}

func NewMemoryCache(defaultExpiration, cleanupInterval time.Duration) *MemoryCache {
	return &MemoryCache{
		cache: gocache.New(defaultExpiration, cleanupInterval),
	}
}

func (c *MemoryCache) Get(ctx context.Context, key string, dest interface{}) error {
	val, found := c.cache.Get(key)
	if !found {
		return ErrCacheMiss
	}

	switch d := dest.(type) {
	case *interface{}:
		*d = val
	default:
		return fmt.Errorf("unsupported destination type")
	}
	return nil
}

func (c *MemoryCache) GetTyped(key string) (interface{}, bool) {
	return c.cache.Get(key)
}

func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.cache.Set(key, value, ttl)
	return nil
}

func (c *MemoryCache) SetDefault(key string, value interface{}) {
	c.cache.SetDefault(key, value)
}

func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.cache.Delete(key)
	return nil
}

func (c *MemoryCache) Flush() {
	c.cache.Flush()
}

func (c *MemoryCache) ItemCount() int {
	return c.cache.ItemCount()
}
