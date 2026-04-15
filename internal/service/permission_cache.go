package service

import "github.com/google/uuid"

// PermissionSet is the in-memory representation of a user's effective
// permissions. Keys are "resource:action" strings; membership is O(1).
type PermissionSet map[string]struct{}

// Has reports whether the set contains the given "resource:action" permission.
func (s PermissionSet) Has(resource, action string) bool {
	_, ok := s[resource+":"+action]
	return ok
}

// Slice returns the permissions as a sorted-by-insertion string slice.
// Used for serialising to JSON responses.
func (s PermissionSet) Slice() []string {
	out := make([]string, 0, len(s))
	for k := range s {
		out = append(out, k)
	}
	return out
}

// PermissionCache holds recently resolved permission sets per user.
// Implementations must be safe for concurrent use.
//
// The interface is deliberately minimal so the in-memory impl here can be
// swapped for a Redis-backed one later without touching callers.
type PermissionCache interface {
	Get(userID uuid.UUID) (PermissionSet, bool)
	Set(userID uuid.UUID, set PermissionSet)
	Invalidate(userID uuid.UUID)
	InvalidateMany(userIDs []uuid.UUID)
}
