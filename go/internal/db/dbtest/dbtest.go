// Package dbtest gives each test a fresh PostgreSQL database initialised with the shared Java scripts.
package dbtest

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/db"
)

// EnvVar names the admin connection string used to create throw-away databases.
const EnvVar = "PETCLINIC_TEST_DATABASE_URL"

// New returns a pool connected to a brand-new database with schema and seed data loaded.
// The test is skipped when PETCLINIC_TEST_DATABASE_URL is not set.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	adminURL := os.Getenv(EnvVar)
	if adminURL == "" {
		t.Skipf("%s not set; skipping database test", EnvVar)
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer admin.Close(ctx)
	name := fmt.Sprintf("petclinic_test_%d_%d", time.Now().UnixNano(), rand.IntN(1_000_000))
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create database: %v", err)
	}
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	u.Path = "/" + name
	pool, err := db.Open(ctx, u.String(), 10*time.Second)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := db.Init(ctx, pool); err != nil {
		t.Fatalf("init: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		c, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			return
		}
		defer c.Close(ctx)
		_, _ = c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
	})
	return pool
}
