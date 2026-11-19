package main

import (
	"fmt"
	"os"

	"ad-network/demand/internal/config"
	"ad-network/demand/internal/infra/db"
	"github.com/mosimosi228/kit/postgres"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
	log := config.Logger(cfg)
	if err := postgres.Migrate(db.MigrateOptions(cfg.Postgres.DSN)); err != nil {
		log.Error("migrate", "err", err)
		os.Exit(1)
	}
}
