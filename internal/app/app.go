package app

import (
	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/cluster"
	httpdelivery "ad-network/demand/internal/app/delivery/http"
	"ad-network/demand/internal/app/delivery/http/handler"
	auctionbid "ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	auctionhandler "ad-network/demand/internal/app/service/auction/handler"
	"ad-network/demand/internal/app/service/auctiontest"
	"ad-network/demand/internal/app/service/budget"
	campaignhandler "ad-network/demand/internal/app/service/campaign/handler"
	campaignauctionhandler "ad-network/demand/internal/app/service/campaignauction/handler"
	campaignlimithandler "ad-network/demand/internal/app/service/campaignlimit/handler"
	"ad-network/demand/internal/app/service/campaignlist"
	campaignlisthandler "ad-network/demand/internal/app/service/campaignlist/handler"
	"ad-network/demand/internal/app/service/campaignprice"
	campaigntargethandler "ad-network/demand/internal/app/service/campaigntarget/handler"
	creativehandler "ad-network/demand/internal/app/service/creative/handler"
	"ad-network/demand/internal/app/service/ctr"
	displaysettingshandler "ad-network/demand/internal/app/service/displaysettings/handler"
	"ad-network/demand/internal/app/service/media"
	nativeassethandler "ad-network/demand/internal/app/service/nativeasset/handler"
	nativeassettypehandler "ad-network/demand/internal/app/service/nativeassettype/handler"
	nativeeventtrackerhandler "ad-network/demand/internal/app/service/nativeeventtracker/handler"
	nativesettingshandler "ad-network/demand/internal/app/service/nativesettings/handler"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	urlsettingshandler "ad-network/demand/internal/app/service/urlsettings/handler"
	"ad-network/demand/internal/app/service/usersettings"
	videosettingshandler "ad-network/demand/internal/app/service/videosettings/handler"
	"ad-network/demand/internal/config"
	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/clickhouse"
	"ad-network/demand/internal/infra/db"
	nsevent "ad-network/demand/internal/infra/eventbus"
	finance "ad-network/demand/modules/finance/adapter"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/blob"
	"github.com/mosimosi228/kit/eventbuslocal"
	"github.com/mosimosi228/kit/iam"
	"github.com/mosimosi228/kit/postgres"
	"log/slog"
	"net/http"
	"time"
)

func noteShow(id string, user, campaign uuid.UUID, payment domain.Payment, micros int64) {
	if err := finance.CommitShow(id, user, campaign, payment, micros); err != nil {
		slog.Error("finance show", "err", err, "bid", id)
	}
}

func noteClick(id string, user, campaign uuid.UUID, payment domain.Payment, micros int64) {
	if err := finance.CommitClick(id, user, campaign, payment, micros); err != nil {
		slog.Error("finance click", "err", err, "bid", id)
	}
}

// Run проверяет миграции, затем отдаёт HTTP, пока ctx не отменён.
func Run(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	iamCfg, err := cfg.IamConfig()
	if err != nil {
		return err
	}
	if _, err = iam.CreateClient(iamCfg); err != nil {
		return err
	}

	if db.HasMigrations() {
		if err := postgres.RequireMigrated(db.MigrateOptions(cfg.Postgres.DSN)); err != nil {
			return err
		}
	}

	pool, err := postgres.Open(ctx, postgres.Options{
		DSN:          cfg.Postgres.DSN,
		AfterConnect: db.RegisterTypes,
	})

	if err != nil {
		return err
	}

	defer pool.Close()
	db.Set(pool)

	if cfg.CDNConfigured() {
		cdn := cfg.Media.CDN
		store, openErr := blob.Open(ctx, blob.Options{
			Endpoint:   cdn.Endpoint,
			Bucket:     cdn.Bucket,
			AccessKey:  cdn.AccessKey,
			SecretKey:  cdn.SecretKey,
			PublicBase: cdn.PublicBase,
			Secure:     cdn.Secure,
		})
		if openErr != nil {
			return fmt.Errorf("media cdn: %w", openErr)
		}
		defer store.Close()
		media.Init(store)
	}

	if err = finance.RequireMigrated(cfg.Postgres.DSN); err != nil {
		return err
	}
	settings, err := budget.ParseSettings(
		cfg.Budget.Shards,
		cfg.Budget.LossTTL,
		cfg.Budget.WinTTL,
		cfg.Budget.Tick,
		cfg.Budget.DayTimezone,
		cfg.Budget.Advertise,
		cfg.Budget.Public,
	)
	if err != nil {
		return err
	}
	fin, err := finance.Open(ctx, pool, "modules/finance/config.yaml", cfg.NATS.Name, finance.TTL{
		Loss: settings.LossTTL,
		Win:  settings.WinTTL,
	})
	if err != nil {
		return err
	}
	defer fin.Close(context.Background())
	auctionbid.UseWallet(finance.Reserve, finance.Release)
	handler.UseWallet(finance.Release, finance.Win, noteShow, noteClick)
	auctiontest.UseWallet(finance.Release)
	auctiontest.UseFund(finance.Ensure)
	infracache.Init()

	if err = campaignlist.Reload(ctx); err != nil {
		return err
	}
	if err = campaignprice.Reload(ctx); err != nil {
		return err
	}
	if err = campaignstore.Reload(ctx); err != nil {
		return err
	}
	if err = targetfilter.Reload(ctx); err != nil {
		return err
	}

	if settings.DayLocation != nil {
		usersettings.SetFallback(settings.DayLocation.String())
	}

	book := budget.New(settings, budget.Postgres{})

	if err = book.Open(ctx, campaignstore.All()); err != nil {
		return err
	}

	budget.Set(book)

	go book.Loop(ctx)

	chdb, err := clickhouse.Open(ctx, cfg.ClickHouse.DSN)
	if err != nil {
		return err
	}
	defer chdb.Close()

	b := eventbuslocal.Open(eventbuslocal.Options{})
	defer b.Close()

	bus.Set(b)
	auctionhandler.Register(b)
	campaignhandler.Register(b)
	campaignauctionhandler.Register(b)
	campaignlimithandler.Register(b)
	campaignlisthandler.Register(b)
	campaigntargethandler.Register(b)
	creativehandler.Register(b)
	displaysettingshandler.Register(b)
	nativeassethandler.Register(b)
	nativeassettypehandler.Register(b)
	nativeeventtrackerhandler.Register(b)
	nativesettingshandler.Register(b)
	urlsettingshandler.Register(b)
	videosettingshandler.Register(b)

	look := &stat.Lookup{
		Local: stat.NewMemory(settings.WinTTL),
		Peer:  &stat.HTTPPeer{Self: settings.Advertise, List: cluster.PeerURLs},
	}
	buf := stat.NewBuffer(chdb, 500, 2000)
	stat.Set(&stat.Runtime{Look: look, Buf: buf, Read: chdb, Loc: settings.DayLocation})
	defer stat.Set(nil)
	go stat.Current().Loop(ctx)
	b.RegisterFanout(domain.EntityStat, stat.Handler(look, buf))

	remote := nsevent.Nop()
	if cfg.NATS.URL != "" {
		var opened nsevent.Bus
		opened, err = nsevent.Open(nsevent.Options{
			URL:  cfg.NATS.URL,
			Name: cfg.NATS.Name,
			OnReconnect: func() {
				cluster.ReloadAll()
				cluster.Announce(opened, cfg.NATS.Name, settings.Advertise, "join")
			},
		})
		if err != nil {
			return err
		}
		defer opened.Close()
		remote = opened
	}
	cluster.Bind(b, remote, cfg.NATS.Name)
	cluster.BindPeers(remote, cfg.NATS.Name, settings.Advertise)
	go cluster.KeepPeers(ctx, remote, cfg.NATS.Name, settings.Advertise)
	if cfg.CTR.Enabled {
		ctr.Start(ctx, cfg.CTR.Interval, ctr.ReadClickHouse(chdb))
	}

	handler.SetGoogleRedirect(cfg.IAM.OAuthRedirectURI)
	srv := &http.Server{
		Addr:              cfg.Listen,
		Handler:           httpdelivery.NewRouter(log, cfg.CORS.Origins),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	slog.Info("Starting server", "listen", cfg.Listen)

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := srv.Shutdown(shutCtx)
		if rt := stat.Current(); rt != nil && rt.Buf != nil {
			rt.Buf.Flush()
		}
		if e := book.Shutdown(shutCtx); e != nil && err == nil {
			err = e
		}
		return err
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
