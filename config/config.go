package config

import (
	"fmt"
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

	// ── TLS ───────────────────────────────────────────────────────────────────
	// SSL_CERT_PATH: directory containing fullchain.pem and privkey.pem.
	// When set, an HTTPS server is started on port 8443 alongside HTTP.
	SSLCertPath string `env:"SSL_CERT_PATH"`

	// ── Observability ─────────────────────────────────────────────────────────
	// SENTRY_DSN: when set, Error/Fatal/Panic entries are forwarded to Sentry.
	SentryDSN string `env:"SENTRY_DSN"`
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
