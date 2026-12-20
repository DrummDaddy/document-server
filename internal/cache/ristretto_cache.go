package cache

import (
	"time"

	"github.com/dgraph-io/ristretto/v2"
)

type Cache interface {
	Get(key string) (any, bool)
	Set(key string, value any, cost int64, ttl time.Duration)
	InvalidateByPrefix(prefix string)
	Invalidate(key string)
	Close()
}

type ristrettoCache struct {
	cache *ristretto.Cache[string, any]
	ttl   time.Duration
}

func NewRistrettoCache(numCounters, maxCost int64, ttl time.Duration) (Cache, error) {
	cache, err := ristretto.NewCache(&ristretto.Config[string, any]{
		NumCounters: numCounters,
		MaxCost:     maxCost,
		BufferItems: 64,
	})
	if err != nil {
		return nil, err
	}
	return &ristrettoCache{cache: cache, ttl: ttl}, nil
}

func (c *ristrettoCache) Get(key string) (any, bool) {
	return c.cache.Get(key)
}

func (c *ristrettoCache) Set(key string, value any, cost int64, ttl time.Duration) {
	c.cache.SetWithTTL(key, value, cost, ttl)
}

func (c *ristrettoCache) Invalidate(key string) {
	c.cache.Del(key)
}

func (c *ristrettoCache) InvalidateByPrefix(prefix string) {
	c.cache.Clear()
}

func (c *ristrettoCache) Close() {
	c.cache.Close()
}
