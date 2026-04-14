package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/api/params"
)

// HealthService defines the business operations for the health domain.
type HealthService interface {
	// Liveness returns a minimal response — confirms the process is up.
	// Used by GET /health. No dependency probes.
	Liveness(ctx context.Context) (*params.LivenessResponse, error)

	// Check runs all dependency probes and returns the full health status.
	// Used by GET /health/live.
	Check(ctx context.Context) (*params.HealthResponse, error)
}
