package repository

import (
	"context"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type healthRepoImpl struct {
	db *pgxpool.Pool
}

// NewHealthRepo returns a HealthRepo backed by the given connection pool.
func NewHealthRepo(db *pgxpool.Pool) HealthRepo {
	return &healthRepoImpl{db: db}
}

func (r *healthRepoImpl) Ping(ctx context.Context) error {
	if err := r.db.Ping(ctx); err != nil {
		logger.Log.Errorf("healthRepoImpl -> Ping: database ping failed: %v", err)
		return err
	}
	logger.Log.Debugf("healthRepoImpl -> Ping: database ping successful")
	return nil
}

func (r *healthRepoImpl) GetPoolStats() PoolStats {
	s := r.db.Stat()
	return PoolStats{
		MaxConns:          s.MaxConns(),
		TotalConns:        s.TotalConns(),
		IdleConns:         s.IdleConns(),
		AcquiredConns:     s.AcquiredConns(),
		ConstructingConns: s.ConstructingConns(),
	}
}
