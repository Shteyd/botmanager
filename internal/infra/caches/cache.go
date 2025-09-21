package caches

import (
	"sync"
)

type BasicCache[K comparable, V any] struct {
	mu    sync.RWMutex
	store map[K]V
}

func NewBasicCache[K comparable, V any]() *BasicCache[K, V] {
	return &BasicCache[K, V]{
		mu:    sync.RWMutex{},
		store: make(map[K]V),
	}
}

func (c *BasicCache[K, V]) Put(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = value
}

func (c *BasicCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, found := c.store[key]
	return value, found
}

func (c *BasicCache[K, V]) Remove(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.store, key)
}

func (c *BasicCache[K, V]) LockAndWork(action func(storage map[K]V)) {
	c.mu.Lock()
	defer c.mu.Unlock()

	action(c.store)
}
