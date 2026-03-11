package caching

import (
	"sync"
	"time"
)

type InMemoryCacheItem struct {
	Value      any
	Expiration int64
}

type InMemoryCache struct {
	items map[string]InMemoryCacheItem
	mu    sync.RWMutex
}

func NewInMemoryCache() *InMemoryCache {
	return &InMemoryCache{
		items: make(map[string]InMemoryCacheItem),
	}
}

func (im *InMemoryCache) Set(key string, value any) {
	im.mu.Lock()
	defer im.mu.Unlock()

	im.items[key] = InMemoryCacheItem{
		Value:      value,
		Expiration: -1,
	}
}

func (im *InMemoryCache) SetTtl(key string, value any, ttl time.Duration) {
	im.mu.Lock()
	defer im.mu.Unlock()

	im.items[key] = InMemoryCacheItem{
		Value:      value,
		Expiration: time.Now().Add(ttl).Unix(),
	}
}

func (im *InMemoryCache) Get(key string) (any, bool) {
	im.mu.Lock()
	defer im.mu.Unlock()

	item, found := im.items[key]
	if !found || (item.Expiration > 0 && time.Now().Unix() > item.Expiration) {
		if found {
			delete(im.items, key)
		}

		return nil, false
	}

	return item, true
}

func (im *InMemoryCache) Delete(key string) {
	im.mu.Lock()
	defer im.mu.Unlock()

	delete(im.items, key)
}
