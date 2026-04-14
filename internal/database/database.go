package database

import (
	"context"
	"fmt"
	"time"

	"database/sql"

	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/database/seeds"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	// Register Go-based migrations via init().
	_ "github.com/base_go_lang/backend/internal/database/migrations"
)

const (
	maxConnectDuration = 30 * time.Second
	initialRetryDelay  = 3 * time.Second
	maxRetryDelay      = 30 * time.Second
)

// NewPool creates a pgx connection pool with explicit pool configuration and
// exponential-backoff retry. Pool settings are read from Config so they can be
// tuned per environment without recompiling.
func NewPool(cfg *config.Config) (*pgxpool.Pool, error) {
	if cfg.DatabaseURL == "" {
		logger.Log.Errorf("database.NewPool: DATABASE_URL is not set")
		return nil, fmt.Errorf("database.NewPool: DATABASE_URL is not set")
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		logger.Log.Errorf("database.NewPool: invalid DATABASE_URL: %v", err)
		return nil, fmt.Errorf("database.NewPool: invalid DATABASE_URL: %w", err)
	}

	// Apply explicit pool settings from config.
	// pgxpool.New(ctx, url) would silently use pgx defaults; this makes every
	// knob visible and overridable via environment variables.
	poolCfg.MaxConns = cfg.DBMaxConns
	poolCfg.MinConns = cfg.DBMinConns
	poolCfg.MaxConnLifetime = cfg.DBMaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	poolCfg.HealthCheckPeriod = cfg.DBHealthCheckPeriod
	poolCfg.ConnConfig.ConnectTimeout = cfg.DBConnectTimeout

	logger.Log.Infof(
		"database.NewPool: pool config — maxConns=%d minConns=%d maxLifetime=%s maxIdleTime=%s connectTimeout=%s healthCheck=%s",
		poolCfg.MaxConns, poolCfg.MinConns,
		poolCfg.MaxConnLifetime, poolCfg.MaxConnIdleTime,
		poolCfg.ConnConfig.ConnectTimeout, poolCfg.HealthCheckPeriod,
	)

	var (
		pool       *pgxpool.Pool
		connectErr error
		start      = time.Now()
		retryDelay = initialRetryDelay
	)

	for {
		pool, connectErr = pgxpool.NewWithConfig(context.Background(), poolCfg)
		if connectErr == nil {
			if pingErr := pool.Ping(context.Background()); pingErr == nil {
				stat := pool.Stat()
				logger.Log.Infof(
					"database.NewPool: connection established — totalConns=%d maxConns=%d",
					stat.TotalConns(), stat.MaxConns(),
				)
				return pool, nil
			} else {
				pool.Close()
				connectErr = pingErr
			}
		}

		if time.Since(start) > maxConnectDuration {
			break
		}

		logger.Log.Warnf("database.NewPool: connection failed (%v), retrying in %v...", connectErr, retryDelay)
		time.Sleep(retryDelay)

		if retryDelay < maxRetryDelay {
			retryDelay *= 2
		}
	}

	logger.Log.Errorf("database.NewPool: could not connect after %s: %v", maxConnectDuration, connectErr)
	return nil, fmt.Errorf("database.NewPool: could not connect after %s: %w", maxConnectDuration, connectErr)
}

// RunMigrations runs all pending Go migrations registered in internal/database/migrations/.
// Migration files follow the naming convention: YYYYMMDDHHMM_description.go
func RunMigrations(pool *pgxpool.Pool) error {
	db, err := openStdlib(pool)
	if err != nil {
		return err
	}
	defer db.Close()

	goose.SetLogger(goose.NopLogger())

	if err := goose.SetDialect("postgres"); err != nil {
		logger.Log.Errorf("database.RunMigrations: set dialect: %v", err)
		return fmt.Errorf("database.RunMigrations: set dialect: %w", err)
	}

	if err := goose.Up(db, "."); err != nil {
		logger.Log.Errorf("database.RunMigrations: %v", err)
		return fmt.Errorf("database.RunMigrations: %w", err)
	}

	logger.Log.Infof("database.RunMigrations: all migrations applied")
	return nil
}

// RunSeeders runs all data seeders. Only call when RUN_SEEDS=true.
func RunSeeders(pool *pgxpool.Pool) error {
	if err := seeds.Run(pool); err != nil {
		logger.Log.Errorf("database.RunSeeders: %v", err)
		return fmt.Errorf("database.RunSeeders: %w", err)
	}
	logger.Log.Infof("database.RunSeeders: all seeders completed")
	return nil
}

// openStdlib wraps the pgx pool in a database/sql handle so goose can use it.
func openStdlib(pool *pgxpool.Pool) (*sql.DB, error) {
	db := stdlib.OpenDBFromPool(pool)
	if err := db.Ping(); err != nil {
		logger.Log.Errorf("database.openStdlib: ping failed: %v", err)
		return nil, fmt.Errorf("database.openStdlib: ping failed: %w", err)
	}
	return db, nil
}
