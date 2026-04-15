package service

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type cacheEntry struct {
	set       PermissionSet
	expiresAt time.Time
}

// inMemoryPermissionCache is a sync.Map-backed PermissionCache with per-entry TTL.
// Entries are lazily evicted on Get, and a background sweeper removes stale
// entries every minute to keep memory bounded when users stop making requests.
type inMemoryPermissionCache struct {
	entries sync.Map // key: uuid.UUID → value: cacheEntry
	ttl     time.Duration
}

// NewInMemoryPermissionCache returns an in-memory cache with the given TTL.
// Starts a background sweeper goroutine that runs until the program exits.
func NewInMemoryPermissionCache(ttl time.Duration) PermissionCache {
	c := &inMemoryPermissionCache{ttl: ttl}
	go c.sweepLoop()
	return c
}

func (c *inMemoryPermissionCache) Get(userID uuid.UUID) (PermissionSet, bool) {
	v, ok := c.entries.Load(userID)
	if !ok {
		return nil, false
	}
	e := v.(cacheEntry)
	if time.Now().After(e.expiresAt) {
		c.entries.Delete(userID)
		return nil, false
	}
	return e.set, true
}

func (c *inMemoryPermissionCache) Set(userID uuid.UUID, set PermissionSet) {
	c.entries.Store(userID, cacheEntry{
		set:       set,
		expiresAt: time.Now().Add(c.ttl),
	})
}

func (c *inMemoryPermissionCache) Invalidate(userID uuid.UUID) {
	c.entries.Delete(userID)
}

func (c *inMemoryPermissionCache) InvalidateMany(userIDs []uuid.UUID) {
	for _, id := range userIDs {
		c.entries.Delete(id)
	}
}

// sweepLoop periodically removes expired entries. Runs forever — the only
// cost is one minute tick per process. Acceptable for a long-running server.
func (c *inMemoryPermissionCache) sweepLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		now := time.Now()
		c.entries.Range(func(key, value any) bool {
			if now.After(value.(cacheEntry).expiresAt) {
				c.entries.Delete(key)
			}
			return true
		})
	}
}
