package repository

import "context"

// PoolStats is a point-in-time snapshot of the connection pool counters.
type PoolStats struct {
	MaxConns          int32
	TotalConns        int32
	IdleConns         int32
	AcquiredConns     int32
	ConstructingConns int32
}

// HealthRepo defines data-access operations for the health domain.
type HealthRepo interface {
	// Ping checks that the database is reachable.
	Ping(ctx context.Context) error
	// GetPoolStats returns a snapshot of current pool utilisation counters.
	GetPoolStats() PoolStats
}
