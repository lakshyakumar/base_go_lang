package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Config holds every value the application reads from the environment.
// Struct tags drive both parsing (env) and defaults (envDefault).
// Add new env vars here — never call os.Getenv anywhere else.
type Config struct {
	// ── Server ────────────────────────────────────────────────────────────────
	Port    string `env:"PORT"    envDefault:"8080"`
	Env     string `env:"ENV"     envDefault:"production"`
	Version string `env:"VERSION" envDefault:"0.1.0"`
	// SERVER=PRODUCTION switches log level to Info and Sentry to release mode.
	Server string `env:"SERVER" envDefault:"development"`

	// ── Database ──────────────────────────────────────────────────────────────
	DatabaseURL string `env:"DATABASE_URL"`

	// Pool sizing
	// DB_MAX_CONNS: upper bound on open connections. Tune to (core_count * 2) + disk_spindles.
	DBMaxConns int32 `env:"DB_MAX_CONNS" envDefault:"10"`
	// DB_MIN_CONNS: connections kept warm even when idle. Avoids cold-start latency spikes.
	DBMinConns int32 `env:"DB_MIN_CONNS" envDefault:"2"`

	// Pool timeouts
	// DB_MAX_CONN_LIFETIME: max age of any connection before it is recycled.
	DBMaxConnLifetime time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
	// DB_MAX_CONN_IDLE_TIME: how long an idle connection is kept before closing.
	DBMaxConnIdleTime time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"30m"`
	// DB_CONNECT_TIMEOUT: per-attempt dial timeout when establishing a new connection.
	DBConnectTimeout time.Duration `env:"DB_CONNECT_TIMEOUT" envDefault:"10s"`
	// DB_HEALTH_CHECK_PERIOD: how often pgxpool probes idle connections in the background.
	DBHealthCheckPeriod time.Duration `env:"DB_HEALTH_CHECK_PERIOD" envDefault:"30s"`

	// ── Logging ───────────────────────────────────────────────────────────────
	// LOG_LEVEL: trace | debug | info | warn | error | fatal | panic
	// Defaults to debug (dev) or info (SERVER=PRODUCTION) when unset.
	LogLevel string `env:"LOG_LEVEL"`
	// LOG_FILE: absolute path for the rotating log file.
	// When unset, logs go to stdout only.
	LogFile string `env:"LOG_FILE"`

	// ── Database lifecycle ────────────────────────────────────────────────────
	// RUN_SEEDS: set to true to execute seeders on startup.
	RunSeeds bool `env:"RUN_SEEDS" envDefault:"false"`

	// ── Processors ────────────────────────────────────────────────────────────
	// WEBHOOK_PROCESSOR_INTERVAL_SECS: poll interval for the webhook processor.
	WebhookProcessorIntervalSecs int `env:"WEBHOOK_PROCESSOR_INTERVAL_SECS" envDefault:"10"`

	// ── Application ──────────────────────────────────────────────────────────
	// APP_URL is the public base URL of the backend (e.g. https://api.base_go_lang.com).
	// Used to build verification and password-reset links in emails.
	AppURL string `env:"APP_URL" envDefault:"http://localhost:8080"`

	// IS_TESTNET is the global blockchain mode. When true, all on-chain operations
	// use testnet endpoints (Sepolia, Tron Shasta, etc.). Defaults to false (mainnet).
	IsTestnet bool `env:"IS_TESTNET" envDefault:"false"`

	// ── Auth ──────────────────────────────────────────────────────────────────
	// JWT_SECRET is intentionally absent from this struct — it is a secret and
	// must never be stored in a serialisable value or logged.
	// Use MustJWTSecret() to read it; it panics at startup if the variable is unset.
	//
	// ACCESS_TOKEN_EXPIRY_MINUTES: lifetime of a signed access token (default 1 hour).
	AccessTokenExpiryMinutes int `env:"ACCESS_TOKEN_EXPIRY_MINUTES" envDefault:"60"`
	// REFRESH_TOKEN_EXPIRY_MINUTES: lifetime of a refresh token (default 7 days).
	RefreshTokenExpiryMinutes int `env:"REFRESH_TOKEN_EXPIRY_MINUTES" envDefault:"10080"`

	// ── Rate Limiting ─────────────────────────────────────────────────────────
	// Per-IP token bucket. Rate = tokens/sec steady-state, Burst = max tokens.
	RateLimitGlobalRate  float64 `env:"RATE_LIMIT_GLOBAL_RATE"  envDefault:"20"`
	RateLimitGlobalBurst float64 `env:"RATE_LIMIT_GLOBAL_BURST" envDefault:"40"`
	RateLimitAuthRate    float64 `env:"RATE_LIMIT_AUTH_RATE"    envDefault:"5"`
	RateLimitAuthBurst   float64 `env:"RATE_LIMIT_AUTH_BURST"   envDefault:"10"`

	// ── Permissions ───────────────────────────────────────────────────────────
	// PERMISSION_CACHE_TTL_MINUTES: how long a resolved permission set is
	// cached in memory. Lower = changes propagate faster; higher = fewer DB hits.
	// Cache is also invalidated on role/permission writes — TTL is a backstop.
	PermissionCacheTTLMinutes int `env:"PERMISSION_CACHE_TTL_MINUTES" envDefault:"5"`

	// ── TLS ───────────────────────────────────────────────────────────────────
	// SSL_CERT_PATH: directory containing fullchain.pem and privkey.pem.
	// When set, an HTTPS server is started on port 8443 alongside HTTP.
	SSLCertPath string `env:"SSL_CERT_PATH"`

	// ── Observability ─────────────────────────────────────────────────────────
	// SENTRY_DSN: when set, Error/Fatal/Panic entries are forwarded to Sentry.
	SentryDSN string `env:"SENTRY_DSN"`
}

// MustJWTSecret reads JWT_SECRET from the environment and panics if it is unset
// or empty. Call this once at startup — the returned bytes are passed directly
// to the auth service and never stored in a struct that could be serialised or logged.
func MustJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		panic("JWT_SECRET environment variable is required but not set")
	}
	return []byte(secret)
}

// SMTPConfig holds credentials for the outbound email relay.
// All fields are required — use MustSMTPConfig() to load and validate them.
type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

// MustSMTPConfig reads SMTP credentials from the environment and panics if any
// required variable is unset or invalid. Call once at startup.
//
//	SMTP_HOST     — relay hostname (e.g. smtp.sendgrid.net)
//	SMTP_PORT     — relay port    (e.g. 587 for STARTTLS)
//	SMTP_USER     — auth username
//	SMTP_PASSWORD — auth password
//	SMTP_FROM     — envelope From address (e.g. noreply@base_go_lang.io)
func MustSMTPConfig() SMTPConfig {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		panic("SMTP_HOST environment variable is required but not set")
	}
	portStr := os.Getenv("SMTP_PORT")
	if portStr == "" {
		panic("SMTP_PORT environment variable is required but not set")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		panic("SMTP_PORT must be a positive integer")
	}
	user := os.Getenv("SMTP_USER")
	if user == "" {
		panic("SMTP_USER environment variable is required but not set")
	}
	password := os.Getenv("SMTP_PASSWORD")
	if password == "" {
		panic("SMTP_PASSWORD environment variable is required but not set")
	}
	from := os.Getenv("SMTP_FROM")
	if from == "" {
		panic("SMTP_FROM environment variable is required but not set")
	}
	return SMTPConfig{
		Host:     host,
		Port:     port,
		User:     user,
		Password: password,
		From:     from,
	}
}

// Load reads the .env file (if present) then parses all environment variables
// into Config. Returns an error if any required tag or type constraint fails.
func Load() (*Config, error) {
	// Silently skip missing .env — environment variables already set take precedence.
	_ = godotenv.Load()

	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		logger.Log.Errorf("config.Load: failed to parse environment variables: %v", err)
		return nil, fmt.Errorf("config.Load: %w", err)
	}
	return cfg, nil
}
