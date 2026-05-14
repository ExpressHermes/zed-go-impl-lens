// Package cache is a small generic versioned cache. Entries are valid only
// while the caller's current version matches the version the entry was
// stored at; bump the version on the producer side (e.g. workspace.Invalidate)
// and existing entries become misses without explicit deletion.
package cache

import "sync"

type entry[V any] struct {
	val     V
	version int64
}

type Cache[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]entry[V]
}

func New[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{m: make(map[K]entry[V])}
}

// Get returns the cached value if it was stored at exactly currentVersion.
func (c *Cache[K, V]) Get(key K, currentVersion int64) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[key]
	if !ok || e.version != currentVersion {
		var zero V
		return zero, false
	}
	return e.val, true
}

func (c *Cache[K, V]) Put(key K, currentVersion int64, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[key] = entry[V]{val: val, version: currentVersion}
}
