package adapter

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"ad-network/demand/internal/domain"
	fincfg "ad-network/demand/modules/finance/internal/config"
	"ad-network/demand/modules/finance/internal/outbox"
	"ad-network/demand/modules/finance/internal/store"
	"ad-network/demand/modules/finance/internal/wallet"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/postgres"
)

// Runtime — кошелёк этого процесса.
type Runtime struct {
	w    *wallet.Wallet
	box  *outbox.Log
	once sync.Once
	err  error
}

var current atomic.Pointer[wallet.Wallet]

// TTL — сроки резерва. Те же loss_ttl и win_ttl, что у лимита кампании.
type TTL struct {
	Loss time.Duration
	Win  time.Duration
}

// Open читает config.yaml модуля, поднимает журнал и порции до приёма ставок.
func Open(ctx context.Context, pool *postgres.Pool, configPath, node string, ttl TTL) (*Runtime, error) {
	cfg, err := fincfg.Load(configPath, node)
	if err != nil {
		return nil, err
	}
	box, err := outbox.Open(cfg.OutboxDir)
	if err != nil {
		return nil, err
	}
	w := wallet.New(cfg, store.NewPostgres(pool), box, ttl.Loss, ttl.Win)
	if err = w.Boot(ctx); err != nil {
		_ = box.Close()
		return nil, err
	}
	w.Loop(ctx)
	current.Store(w)
	return &Runtime{w: w, box: box}, nil
}

// Close проводит журнал, возвращает сдачу и закрывает файлы.
func (r *Runtime) Close(ctx context.Context) error {
	if r == nil {
		return nil
	}
	r.once.Do(func() {
		if cur := current.Load(); cur == r.w {
			current.Store(nil)
		}
		r.err = r.w.Shutdown(ctx)
		if err := r.box.Close(); err != nil && r.err == nil {
			r.err = err
		}
	})
	return r.err
}

// Use подменяет кошелёк в тестах HTTP и шага покупки.
func Use(w *wallet.Wallet) {
	current.Store(w)
}

// Clear убирает тестовый кошелёк.
func Clear() {
	current.Store(nil)
}

// Enabled — кошелёк открыт и режет ставки без денег.
func Enabled() bool {
	return current.Load() != nil
}

// Reserve занимает цену в порции ноды. Пока кошелёк не открыт, ставка не режется.
func Reserve(user, campaign uuid.UUID, bid string, payment domain.Payment, micros int64) bool {
	w := current.Load()
	if w == nil {
		return true
	}
	return w.Reserve(user, campaign, bid, uint8(payment), micros)
}

// Release снимает резерв ставки.
func Release(bid string) {
	if w := current.Load(); w != nil {
		w.Release(bid)
	}
}

// Win переносит резерв на win_ttl. Деньги не двигает.
func Win(bid string) {
	if w := current.Load(); w != nil {
		w.Win(bid)
	}
}

// CommitShow отдаёт показ в журнал, если модель платит за показ.
func CommitShow(bid string, user, campaign uuid.UUID, payment domain.Payment, micros int64) error {
	w := current.Load()
	if w == nil {
		return nil
	}
	return w.CommitShow(bid, user, campaign, uint8(payment), micros)
}

// CommitClick отдаёт клик в журнал, если модель платит за клик.
func CommitClick(bid string, user, campaign uuid.UUID, payment domain.Payment, micros int64) error {
	w := current.Load()
	if w == nil {
		return nil
	}
	return w.CommitClick(bid, user, campaign, uint8(payment), micros)
}

// Covers говорит, хватает ли свободного остатка и живых порций на одну ставку.
func Covers(ctx context.Context, user uuid.UUID, micros int64) (bool, int64, int64, error) {
	w := current.Load()
	if w == nil {
		return true, 0, 0, nil
	}
	view, err := w.View(ctx, user)
	if err != nil {
		return false, 0, 0, err
	}
	if micros <= 0 {
		return true, view.Free, view.Leased, nil
	}
	return view.Total() >= micros, view.Free, view.Leased, nil
}

// Ensure забирает порцию на одну ставку до тестового прогона. На bid path не вызывается.
func Ensure(ctx context.Context, user uuid.UUID, micros int64) error {
	w := current.Load()
	if w == nil {
		return nil
	}
	return w.Ensure(ctx, user, micros)
}
