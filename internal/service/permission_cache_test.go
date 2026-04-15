package service_test

import (
	"sync"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func samplePermSet() service.PermissionSet {
	return service.PermissionSet{
		"users:read":   {},
		"roles:list":   {},
		"reports:view": {},
	}
}

func TestPermissionCache_GetMiss(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(5 * time.Minute)

	_, ok := cache.Get(uuid.New())

	assert.False(t, ok)
}

func TestPermissionCache_SetThenGet(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(5 * time.Minute)
	uid := uuid.New()
	expected := samplePermSet()

	cache.Set(uid, expected)
	got, ok := cache.Get(uid)

	require.True(t, ok)
	assert.Equal(t, expected, got)
}

func TestPermissionCache_TTLExpiry(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(20 * time.Millisecond)
	uid := uuid.New()
	cache.Set(uid, samplePermSet())

	// Sanity: still present immediately.
	_, ok := cache.Get(uid)
	require.True(t, ok)

	time.Sleep(40 * time.Millisecond)

	_, ok = cache.Get(uid)
	assert.False(t, ok, "entry should have expired")
}

func TestPermissionCache_Invalidate(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(5 * time.Minute)
	uid := uuid.New()
	cache.Set(uid, samplePermSet())

	cache.Invalidate(uid)

	_, ok := cache.Get(uid)
	assert.False(t, ok)
}

func TestPermissionCache_InvalidateMany(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(5 * time.Minute)
	ids := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	keep := uuid.New()
	for _, id := range ids {
		cache.Set(id, samplePermSet())
	}
	cache.Set(keep, samplePermSet())

	cache.InvalidateMany(ids)

	for _, id := range ids {
		_, ok := cache.Get(id)
		assert.False(t, ok, "%s should be invalidated", id)
	}
	_, ok := cache.Get(keep)
	assert.True(t, ok, "untouched entry should remain")
}

func TestPermissionCache_ConcurrentReadWrite(t *testing.T) {
	cache := service.NewInMemoryPermissionCache(5 * time.Minute)
	const n = 100
	var wg sync.WaitGroup
	wg.Add(n * 2)

	for i := 0; i < n; i++ {
		uid := uuid.New()
		go func() {
			defer wg.Done()
			cache.Set(uid, samplePermSet())
		}()
		go func() {
			defer wg.Done()
			_, _ = cache.Get(uid)
		}()
	}
	wg.Wait() // race detector will flag any data race; absence of panic = pass
}

func TestPermissionSet_Has(t *testing.T) {
	s := service.PermissionSet{
		"users:read":  {},
		"users:write": {},
	}
	assert.True(t, s.Has("users", "read"))
	assert.True(t, s.Has("users", "write"))
	assert.False(t, s.Has("users", "delete"))
	assert.False(t, s.Has("roles", "read"))
}

func TestPermissionSet_Slice(t *testing.T) {
	s := service.PermissionSet{
		"users:read": {},
		"roles:list": {},
	}
	out := s.Slice()
	assert.Len(t, out, 2)
	assert.ElementsMatch(t, []string{"users:read", "roles:list"}, out)
}
