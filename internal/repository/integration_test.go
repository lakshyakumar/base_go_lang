//go:build integration

package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/database"
	"github.com/jackc/pgx/v5/pgxpool"
	tc "github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// testDB is the shared pool used by all integration tests in this package.
// Initialised once in TestMain, closed after all tests complete.
var testDB *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	pgc, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("testuser"),
		tcpostgres.WithPassword("testpass"),
		tc.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		panic("start postgres container: " + err.Error())
	}

	connStr, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("get connection string: " + err.Error())
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		panic("create pool: " + err.Error())
	}

	if err := database.RunMigrations(pool); err != nil {
		panic("run migrations: " + err.Error())
	}

	testDB = pool

	code := m.Run()

	pool.Close()
	_ = pgc.Terminate(ctx)

	os.Exit(code)
}

// truncate clears one or more tables before a test runs.
// Prevents state leaking between tests that share the same container.
func truncate(t *testing.T, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if _, err := testDB.Exec(context.Background(), "TRUNCATE TABLE "+table+" RESTART IDENTITY CASCADE"); err != nil {
			t.Fatalf("truncate %s: %v", table, err)
		}
	}
}

// maxQueryDuration is the upper bound for a single repository call in tests.
// This is intentionally lenient to avoid flakiness in CI while still catching
// pathological slowness (missing index, sequential scan on large table, etc.).
const maxQueryDuration = 500 * time.Millisecond

// assertFastEnough fails the test if elapsed exceeds maxQueryDuration and
// always logs the actual duration so slow tests are visible in -v output.
func assertFastEnough(t *testing.T, start time.Time, label string) {
	t.Helper()
	elapsed := time.Since(start)
	t.Logf("%-55s %s", label, elapsed)
	if elapsed > maxQueryDuration {
		t.Errorf("%s took %s — exceeded %s threshold", label, elapsed, maxQueryDuration)
	}
}
