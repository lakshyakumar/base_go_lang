package seeds

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type appConfigSeed struct {
	Key         string
	Value       string
	Description string
}

// defaultAppConfigs contains every non-sensitive config value.
// Secrets (JWT_SECRET, SMTP_PASSWORD, DATABASE_URL, SENTRY_DSN, etc.)
// are intentionally excluded — they stay in .env only.
var defaultAppConfigs = []appConfigSeed{
	// ── Server ────────────────────────────────────────────────────────────────
	{Key: "PORT", Value: "8080", Description: "HTTP server listen port"},
	{Key: "ENV", Value: "production", Description: "Application environment (development, staging, production)"},
	{Key: "VERSION", Value: "0.1.0", Description: "Application version string"},
	{Key: "SERVER", Value: "development", Description: "PRODUCTION switches log level to info and enables Sentry release mode"},

	// ── Database pool ─────────────────────────────────────────────────────────
	{Key: "DB_MAX_CONNS", Value: "10", Description: "Upper bound on open DB connections"},
	{Key: "DB_MIN_CONNS", Value: "2", Description: "Connections kept warm when idle"},
	{Key: "DB_MAX_CONN_LIFETIME", Value: "1h", Description: "Max age of any connection before recycling"},
	{Key: "DB_MAX_CONN_IDLE_TIME", Value: "30m", Description: "How long an idle connection is kept before closing"},
	{Key: "DB_CONNECT_TIMEOUT", Value: "10s", Description: "Dial timeout when establishing a new connection"},
	{Key: "DB_HEALTH_CHECK_PERIOD", Value: "30s", Description: "How often pgxpool probes idle connections"},

	// ── Logging ───────────────────────────────────────────────────────────────
	{Key: "LOG_LEVEL", Value: "debug", Description: "Log level: trace | debug | info | warn | error | fatal | panic"},

	// ── Database lifecycle ────────────────────────────────────────────────────
	{Key: "RUN_SEEDS", Value: "false", Description: "Run data seeders on startup (idempotent)"},

	// ── Processors ────────────────────────────────────────────────────────────
	{Key: "WEBHOOK_PROCESSOR_INTERVAL_SECS", Value: "10", Description: "Poll interval in seconds for the webhook processor job"},

	// ── Application ───────────────────────────────────────────────────────────
	{Key: "APP_URL", Value: "http://localhost:8080", Description: "Public backend base URL used for email links"},
	{Key: "IS_TESTNET", Value: "false", Description: "Global blockchain mode: true routes all on-chain ops to testnet endpoints"},

	// ── Auth ──────────────────────────────────────────────────────────────────
	{Key: "ACCESS_TOKEN_EXPIRY_MINUTES", Value: "60", Description: "Lifetime of a signed access token in minutes"},
	{Key: "REFRESH_TOKEN_EXPIRY_MINUTES", Value: "10080", Description: "Lifetime of a refresh token in minutes (default 7 days)"},

	// ── SMTP (non-secret) ─────────────────────────────────────────────────────
	{Key: "SMTP_HOST", Value: "smtp.example.com", Description: "SMTP relay hostname"},
	{Key: "SMTP_PORT", Value: "587", Description: "SMTP relay port (587 for STARTTLS)"},
	{Key: "SMTP_FROM", Value: "no-reply@example.com", Description: "Envelope From address for outbound emails"},

	// ── Rate Limiting ─────────────────────────────────────────────────────────
	{Key: "RATE_LIMIT_GLOBAL_RATE", Value: "20", Description: "Global rate limiter: tokens refilled per second per IP"},
	{Key: "RATE_LIMIT_GLOBAL_BURST", Value: "40", Description: "Global rate limiter: max burst size per IP"},
	{Key: "RATE_LIMIT_AUTH_RATE", Value: "5", Description: "Auth endpoints rate limiter: tokens refilled per second per IP"},
	{Key: "RATE_LIMIT_AUTH_BURST", Value: "10", Description: "Auth endpoints rate limiter: max burst size per IP"},

	// ── Permissions / Roles ───────────────────────────────────────────────────
	// role.<slug>.enabled: env override path: ROLE_<SLUG>_ENABLED → app_configs → roles.enabled.
	// User role is hard-protected from disable in code regardless of value.
	{Key: "role.superadmin.enabled", Value: "true", Description: "SuperAdmin role enabled flag"},
	{Key: "role.admin.enabled", Value: "true", Description: "Admin role enabled flag (read/update on every resource)"},
	{Key: "role.merchant.enabled", Value: "true", Description: "Merchant role enabled flag (default for non-first signups)"},
	{Key: "role.user.enabled", Value: "true", Description: "Empty User role enabled flag (kept for back-compat)"},
	{Key: "PERMISSION_CACHE_TTL_MINUTES", Value: "5", Description: "Permission resolver cache TTL in minutes"},
}

func seedAppConfigs(ctx context.Context, pool *pgxpool.Pool) error {
	for _, c := range defaultAppConfigs {
		_, err := pool.Exec(ctx, `
			INSERT INTO app_configs (key, value, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (key) DO NOTHING
		`, c.Key, c.Value, c.Description)
		if err != nil {
			logger.Log.Errorf("seedAppConfigs: failed to insert %s: %v", c.Key, err)
			return fmt.Errorf("seedAppConfigs: %s: %w", c.Key, err)
		}
	}
	return nil
}
