package service

import (
	"context"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
)

type healthServiceImpl struct {
	repo    repository.HealthRepo
	version string
}

// NewHealthService returns a HealthService wired to the given repository.
func NewHealthService(repo repository.HealthRepo, version string) HealthService {
	return &healthServiceImpl{
		repo:    repo,
		version: version,
	}
}

// Name satisfies InitializableService.
func (s *healthServiceImpl) Name() string {
	return HEALTH_SERVICE
}

// Init satisfies InitializableService. HealthService has no cross-service
// dependencies so this is intentionally empty.
func (s *healthServiceImpl) Init(_ *ServiceRegistry) {}

func (s *healthServiceImpl) Liveness(_ context.Context) (*params.LivenessResponse, error) {
	return &params.LivenessResponse{
		Status:    params.HEALTH_STATUS_OK,
		Version:   s.version,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func (s *healthServiceImpl) Check(ctx context.Context) (*params.HealthResponse, error) {
	logger.Log.Debugf("healthServiceImpl -> Check: running health check")

	stat := s.repo.GetPoolStats()
	resp := &params.HealthResponse{
		Status:    params.HEALTH_STATUS_OK,
		Version:   s.version,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checks: params.HealthChecks{
			Database: "ok",
			Pool: params.PoolStats{
				MaxConns:          stat.MaxConns,
				TotalConns:        stat.TotalConns,
				IdleConns:         stat.IdleConns,
				AcquiredConns:     stat.AcquiredConns,
				ConstructingConns: stat.ConstructingConns,
			},
		},
	}

	if err := s.repo.Ping(ctx); err != nil {
		logger.Log.Warnf("healthServiceImpl -> Check: database unhealthy: %v", err)
		resp.Status = params.HEALTH_STATUS_DEGRADED
		resp.Checks.Database = "unavailable"
	}

	logger.Log.Infof("healthServiceImpl -> Check: status=%s pool=%+v", resp.Status, resp.Checks.Pool)
	return resp, nil
}
