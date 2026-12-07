package adapter

import (
	sqlfiles "ad-network/demand/modules/finance/sql"
	"github.com/mosimosi228/kit/postgres"
)

const migrationsTable = "finance_schema_migrations"

// MigrateOptions направляет golang-migrate на таблицы модуля.
// Номера лежат в finance_schema_migrations и не пересекаются с schema_migrations DSP.
func MigrateOptions(dsn string) postgres.MigrateOptions {
	return postgres.MigrateOptions{
		DSN:           dsn,
		MigrationsFS:  sqlfiles.FS,
		MigrationsDir: "migrations",
		Table:         migrationsTable,
	}
}

// RequireMigrated останавливает процесс, если миграции модуля не применены.
func RequireMigrated(dsn string) error {
	return postgres.RequireMigrated(MigrateOptions(dsn))
}
