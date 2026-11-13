package app

import (
	"ad-network/demand/internal/app/bus"
	httpdelivery "ad-network/demand/internal/app/delivery/http"
	"ad-network/demand/internal/config"
	infracache "ad-network/demand/internal/infra/cache"
	"context"
	"errors"
	"github.com/mosimosi228/kit/eventbuslocal"
	"log/slog"
	"net/http"
	"time"
)

// Run checks migrations, then serves HTTP until ctx is canceled.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	//if db.HasMigrations() {
	//	if err := postgres.RequireMigrated(db.MigrateOptions(cfg.Postgres.DSN)); err != nil {
	//		return err
	//	}
	//}

	//pool, err := postgres.Open(ctx, postgres.Options{DSN: cfg.Postgres.DSN})

	//if err != nil {
	//	return err
	//}

	//defer pool.Close()
	//db.Set(pool)
	infracache.Init()

	b := eventbuslocal.Open(eventbuslocal.Options{})
	defer b.Close()

	bus.Set(b)
	//projecthandler.Register(b)

	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           httpdelivery.NewRouter(log, cfg.CORS.Origins),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
