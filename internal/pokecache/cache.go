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
	m    *sync.Mutex
}

func NewCache(interval time.Duration) Cache {
	newCache := Cache{
		data: map[string]cacheEntry{},
		m:    &sync.Mutex{},
	}
	go newCache.reapLoop(interval)
	return newCache
}

func (c Cache) Add(key string, val []byte) {
	c.m.Lock()
	defer c.m.Unlock()

	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c Cache) Get(key string) ([]byte, bool) {
	data, ok := c.data[key]
	return data.val, ok
}

func (c Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	for {
		select {
		case current := <-ticker.C:
			c.m.Lock()
			for k, v := range c.data {
				if v.createdAt.Compare(current) == -1 {
					delete(c.data, k)
				}
			}
			c.m.Unlock()
		}
	}
}
