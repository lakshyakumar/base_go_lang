// @title           stableBridge API
// @version         0.1.0
// @description     Crypto payment rail backend — deposit address generation, webhook handling, internal ledger.
// @host            localhost:8080
// @BasePath        /api/v1
// @schemes         http https
//
// @securityDefinitions.apikey BearerAuth
// @in                         header
// @name                       Authorization
// @description                Paste your access token here. The "Bearer " prefix is optional — the server accepts both "Bearer <token>" and just "<token>". Obtain via POST /auth/verify-login-otp.

package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/base_go_lang/backend/docs"

	"github.com/base_go_lang/backend/cmd/server/processor"
	"github.com/base_go_lang/backend/config"
	"github.com/base_go_lang/backend/internal/api"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/database"
	"github.com/base_go_lang/backend/internal/registry"
	"github.com/base_go_lang/backend/pkg/logger"
)

const httpsPort = ":8443"

func main() {
	validators.SetupValidators()

	cfg, err := config.Load()
	if err != nil {
		logger.Log.Fatalf("main: failed to load config: %v", err)
	}

	if cfg.SentryDSN != "" {
		if err := logger.ConfigureSentry(cfg.SentryDSN); err != nil {
			logger.Log.Warnf("main: sentry setup failed: %v", err)
		}
	}

	// ── Database ──────────────────────────────────────────────────────────────
	pool, err := database.NewPool(cfg)
	if err != nil {
		logger.Log.Fatalf("main: failed to connect to database: %v", err)
	}

	if err := database.RunMigrations(pool); err != nil {
		logger.Log.Fatalf("main: migrations failed: %v", err)
	}

	if cfg.RunSeeds {
		if err := database.RunSeeders(pool); err != nil {
			logger.Log.Fatalf("main: seeders failed: %v", err)
		}
	}

	// ── Registry ──────────────────────────────────────────────────────────────
	reg := registry.New(cfg, pool)
	defer reg.Close()

	if err := reg.Startup(context.Background()); err != nil {
		logger.Log.Fatalf("main: startup failed: %v", err)
	}

	// ── Mode: processor or API server ─────────────────────────────────────────
	if len(os.Args) > 1 {
		processor.Execute(reg.Services)
		return
	}

	startServer(cfg, reg)
}

func startServer(cfg *config.Config, reg *registry.Registry) {
	r := api.NewRouter(api.RouterConfig{
		HealthHandler:      reg.GetHealthHandler(),
		AppConfigHandler:   reg.GetAppConfigHandler(),
		UserHandler:        reg.GetUserHandler(),
		AuthHandler:        reg.GetAuthHandler(),
		RoleHandler:        reg.GetRoleHandler(),
		CurrencyHandler:    reg.GetCurrencyHandler(),
		ActivityLogHandler: reg.GetActivityLogHandler(),
		AuthMiddleware:     reg.GetAuthMiddleware(),
		PermissionService:  reg.Services.GetPermissionService(),
		GlobalLimiter:      reg.GetGlobalLimiter(),
		AuthLimiter:        reg.GetAuthLimiter(),
		Env:                cfg.Env,
	})

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// HTTP
	go func() {
		logger.Log.Infof("main: HTTP server listening on :%s (env=%s version=%s)", cfg.Port, cfg.Env, cfg.Version)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("main: HTTP server error: %v", err)
		}
	}()

	// HTTPS — only when SSL_CERT_PATH is set and certs exist
	httpsServer := startHTTPS(cfg, r)

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Infof("main: shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Log.Errorf("main: HTTP server shutdown error: %v", err)
	}

	if httpsServer != nil {
		if err := httpsServer.Shutdown(ctx); err != nil {
			logger.Log.Errorf("main: HTTPS server shutdown error: %v", err)
		}
	}

	logger.Log.Infof("main: servers stopped")
}

// startHTTPS starts the TLS server in a goroutine when SSL_CERT_PATH is
// configured and both cert files exist. Returns nil when HTTPS is not started.
func startHTTPS(cfg *config.Config, handler http.Handler) *http.Server {
	if cfg.SSLCertPath == "" {
		logger.Log.Infof("main: SSL_CERT_PATH not set — HTTPS server will not start")
		return nil
	}

	certFile := filepath.Join(cfg.SSLCertPath, "fullchain.pem")
	keyFile := filepath.Join(cfg.SSLCertPath, "privkey.pem")

	if _, err := os.Stat(certFile); os.IsNotExist(err) {
		logger.Log.Errorf("main: cert file not found at %s — HTTPS server will not start", certFile)
		return nil
	}
	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		logger.Log.Errorf("main: key file not found at %s — HTTPS server will not start", keyFile)
		return nil
	}

	srv := &http.Server{
		Addr:         httpsPort,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Log.Infof("main: HTTPS server listening on %s", httpsPort)
		if err := srv.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("main: HTTPS server error: %v", err)
		}
	}()

	return srv
}
