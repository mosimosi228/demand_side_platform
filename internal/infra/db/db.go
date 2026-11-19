package db

import (
	"context"
	"fmt"
	"io/fs"

	"ad-network/demand/internal/infra/db/maps"
	"ad-network/demand/sql"
	"github.com/jackc/pgx/v5"
	"github.com/mosimosi228/kit/postgres"
)

// Q is the process-wide sqlc handle.
var Q *mapping.Queries

var pool *postgres.Pool

// RegisterTypes teaches pgx the category enum and its array.
// Without the array OID, an insert of categories fails to encode.
func RegisterTypes(ctx context.Context, conn *pgx.Conn) error {
	for _, name := range []string{"iab_category_type", "_iab_category_type"} {
		dataType, err := conn.LoadType(ctx, name)
		if err != nil {
			return fmt.Errorf("postgres type %s: %w", name, err)
		}
		conn.TypeMap().RegisterType(dataType)
	}
	return nil
}

// Set binds Q to the open pool.
func Set(p *postgres.Pool) {
	pool = p
	Q = mapping.New(p)
}

// Begin starts a database transaction.
func Begin(ctx context.Context) (pgx.Tx, error) {
	return pool.Begin(ctx)
}

// InTx runs fn in one transaction and commits when fn returns nil.
func InTx(ctx context.Context, fn func(*mapping.Queries) error) error {
	tx, err := Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = fn(Q.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// HasMigrations reports whether sql/migrations contains any *.up.sql files.
func HasMigrations() bool {
	matches, err := fs.Glob(sqlfiles.FS, "migrations/*.up.sql")
	return err == nil && len(matches) > 0
}

// MigrateOptions points golang-migrate at the embedded SQL files.
func MigrateOptions(dsn string) postgres.MigrateOptions {
	return postgres.MigrateOptions{
		DSN:           dsn,
		MigrationsFS:  sqlfiles.FS,
		MigrationsDir: "migrations",
	}
}
