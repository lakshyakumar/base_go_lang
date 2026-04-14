package params

// HealthStatus represents the overall health state of the service.
type HealthStatus string

const (
	HEALTH_STATUS_OK       HealthStatus = "ok"
	HEALTH_STATUS_DEGRADED HealthStatus = "degraded"
)

// LivenessResponse is the response body for GET /health.
// No dependency probes — only confirms the process is alive.
type LivenessResponse struct {
	Status    HealthStatus `json:"status"`
	Version   string       `json:"version"`
	Timestamp string       `json:"timestamp"`
}

// HealthResponse is the response body for GET /health/live.
// Includes the result of every dependency probe.
type HealthResponse struct {
	Status    HealthStatus `json:"status"`
	Version   string       `json:"version"`
	Timestamp string       `json:"timestamp"`
	Checks    HealthChecks `json:"checks"`
}

// HealthChecks holds the result of each individual dependency probe.
type HealthChecks struct {
	Database string    `json:"database"`
	Pool     PoolStats `json:"pool"`
}

// PoolStats is a point-in-time snapshot of connection pool utilisation.
type PoolStats struct {
	MaxConns          int32 `json:"maxConns"`
	TotalConns        int32 `json:"totalConns"`
	IdleConns         int32 `json:"idleConns"`
	AcquiredConns     int32 `json:"acquiredConns"`
	ConstructingConns int32 `json:"constructingConns"`
}
