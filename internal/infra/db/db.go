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

// Q — общий sqlc-хендл процесса.
var Q *mapping.Queries

var pool *postgres.Pool

// RegisterTypes сообщает pgx enum категорий и его массив.
// Без OID массива вставка categories не кодируется.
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

// Set привязывает Q к открытому пулу.
func Set(p *postgres.Pool) {
	pool = p
	Q = mapping.New(p)
}

// Begin открывает транзакцию базы.
func Begin(ctx context.Context) (pgx.Tx, error) {
	return pool.Begin(ctx)
}

// InTx выполняет fn в одной транзакции и коммитит, если fn вернул nil.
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

// HasMigrations сообщает, есть ли в sql/migrations файлы *.up.sql.
func HasMigrations() bool {
	matches, err := fs.Glob(sqlfiles.FS, "migrations/*.up.sql")
	return err == nil && len(matches) > 0
}

// MigrateOptions направляет golang-migrate на встроенные SQL-файлы.
func MigrateOptions(dsn string) postgres.MigrateOptions {
	return postgres.MigrateOptions{
		DSN:           dsn,
		MigrationsFS:  sqlfiles.FS,
		MigrationsDir: "migrations",
	}
}
