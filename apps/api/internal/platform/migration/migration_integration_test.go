package migration_test

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/datasnoop/datasnoop/apps/api/internal/platform/migration"
	"github.com/datasnoop/datasnoop/apps/api/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// emptyDatabase creates a separate database without the TimescaleDB extension,
// so these tests never change the schema other integration tests rely on.
func emptyDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATASNOOP_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("DATASNOOP_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	name := fmt.Sprintf("migration_test_%d", time.Now().UnixNano())
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier+" TEMPLATE template0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func queryInt(t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()
	var value int
	if err := pool.QueryRow(context.Background(), query).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func requireCompleteSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if tables := queryInt(t, pool, "SELECT count(*) FROM pg_tables WHERE schemaname='public' AND tablename IN ('services','hosts','resources','operation_identities','operations','logs','metrics','retention_cycles')"); tables != 8 {
		t.Errorf("schema has %d of 8 tables", tables)
	}
	if hypertables := queryInt(t, pool, "SELECT count(*) FROM timescaledb_information.hypertables"); hypertables != 3 {
		t.Errorf("schema has %d of 3 hypertables", hypertables)
	}
	if versions := queryInt(t, pool, "SELECT count(*) FROM schema_migrations"); versions != 3 {
		t.Errorf("recorded %d of 3 migrations", versions)
	}
}

func TestApplyCreatesSchemaOnceAndKeepsDataOnRestart(t *testing.T) {
	pool := emptyDatabase(t)
	ctx := context.Background()
	if err := migration.Apply(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	requireCompleteSchema(t, pool)
	if _, err := pool.Exec(ctx, "INSERT INTO services (name) VALUES ('checkout')"); err != nil {
		t.Fatal(err)
	}
	const firstApplied = "SELECT extract(epoch FROM min(applied_at))::bigint FROM schema_migrations"
	before := queryInt(t, pool, firstApplied)

	if err := migration.Apply(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	requireCompleteSchema(t, pool)
	if after := queryInt(t, pool, firstApplied); after != before {
		t.Errorf("restart recorded migrations again")
	}
	if services := queryInt(t, pool, "SELECT count(*) FROM services"); services != 1 {
		t.Errorf("restart kept %d of 1 services", services)
	}
}

func TestApplyAdoptsSchemaCreatedWithoutTracking(t *testing.T) {
	pool := emptyDatabase(t)
	ctx := context.Background()
	if err := migration.Apply(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "DROP TABLE schema_migrations"); err != nil {
		t.Fatal(err)
	}
	if err := migration.Apply(ctx, pool, migrations.Files); err != nil {
		t.Fatal(err)
	}
	requireCompleteSchema(t, pool)
}

func TestApplySerializesConcurrentStarts(t *testing.T) {
	pool := emptyDatabase(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	failures := make([]error, 4)
	start := make(chan struct{})
	var group sync.WaitGroup
	for index := range failures {
		group.Go(func() {
			<-start
			failures[index] = migration.Apply(ctx, pool, migrations.Files)
		})
	}
	close(start)
	group.Wait()
	for index, err := range failures {
		if err != nil {
			t.Errorf("start %d: %v", index, err)
		}
	}
	requireCompleteSchema(t, pool)
}

func TestApplyLeavesNoPartialSchemaOnFailure(t *testing.T) {
	pool := emptyDatabase(t)
	files := fstest.MapFS{
		"000001_valid.up.sql":  {Data: []byte("CREATE TABLE partial (id BIGINT);")},
		"000002_broken.up.sql": {Data: []byte("CREATE TABLE;")},
	}
	if err := migration.Apply(context.Background(), pool, files); err == nil {
		t.Fatal("expected an error")
	}
	if tables := queryInt(t, pool, "SELECT count(*) FROM pg_tables WHERE schemaname='public'"); tables != 0 {
		t.Errorf("failed migration left %d tables", tables)
	}
}
