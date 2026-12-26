// Package migration prepares the database schema when the server starts.
package migration

import (
	"context"
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lockKey identifies DataSnoop schema changes among PostgreSQL advisory locks.
const lockKey int64 = 0x64617461736e6f6f

type migration struct {
	version int64
	name    string
	sql     string
}

// Apply runs every migration in files that the database has not recorded yet.
//
// All pending migrations share one transaction, so a failure leaves the schema
// unchanged. A transaction-scoped advisory lock makes servers starting at the
// same time wait for each other.
func Apply(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	migrations, err := load(files)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(transaction pgx.Tx) error {
		if _, err := transaction.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockKey); err != nil {
			return fmt.Errorf("lock schema migrations: %w", err)
		}
		if _, err := transaction.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version BIGINT PRIMARY KEY, name TEXT NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
			return fmt.Errorf("prepare migration tracking: %w", err)
		}
		applied, err := appliedVersions(ctx, transaction)
		if err != nil {
			return fmt.Errorf("read applied migrations: %w", err)
		}
		for _, item := range migrations {
			if applied[item.version] {
				continue
			}
			if _, err := transaction.Exec(ctx, item.sql); err != nil {
				return fmt.Errorf("apply migration %s: %w", item.name, err)
			}
			if _, err := transaction.Exec(ctx, "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)", item.version, item.name); err != nil {
				return fmt.Errorf("record migration %s: %w", item.name, err)
			}
		}
		return nil
	})
}

func appliedVersions(ctx context.Context, transaction pgx.Tx) (map[int64]bool, error) {
	rows, err := transaction.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	versions, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	applied := make(map[int64]bool, len(versions))
	for _, version := range versions {
		applied[version] = true
	}
	return applied, nil
}

// load reads migrations in file name order, which is version order because
// versions are zero-padded.
func load(files fs.FS) ([]migration, error) {
	names, err := fs.Glob(files, "*.up.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("list migrations: no migration files found")
	}
	migrations := make([]migration, 0, len(names))
	for _, name := range names {
		prefix, _, _ := strings.Cut(name, "_")
		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("migration %s must start with a numeric version", name)
		}
		if count := len(migrations); count > 0 && version <= migrations[count-1].version {
			return nil, fmt.Errorf("migration %s must have a higher version than %s", name, migrations[count-1].name)
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", name, err)
		}
		migrations = append(migrations, migration{version: version, name: name, sql: string(content)})
	}
	return migrations, nil
}
