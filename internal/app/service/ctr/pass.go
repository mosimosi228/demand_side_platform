package ctr

import (
	"context"
	"log/slog"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/clickhouse"
	"ad-network/demand/internal/infra/db"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// Counts — показы и клики креатива из stat_daily.
type Counts struct {
	Impressions uint64
	Clicks      uint64
}

// Report — срез ClickHouse. Live false значит склада нет и писать нечего.
type Report struct {
	Live bool
	ByID map[uuid.UUID]Counts
}

// Pass — один пересчёт. Зависимости подменяются в тесте.
type Pass struct {
	Read   func(context.Context) (Report, error)
	List   func(context.Context) ([]uuid.UUID, error)
	Save   func(context.Context, []uuid.UUID, []float64) (int64, error)
	Reload func(context.Context) error
	Fanout func()
}

// Start запускает пересчёт сразу и дальше каждые every. Выключенный конфиг сюда не приходит.
func Start(ctx context.Context, every time.Duration, read func(context.Context) (Report, error)) {
	p := Pass{
		Read:   read,
		List:   listCreativeIDs,
		Save:   saveCTR,
		Reload: campaignstore.Reload,
		Fanout: fanout,
	}
	go p.Loop(ctx, every)
}

// ReadClickHouse переводит суммы ClickHouse в Report. Пустой dsn — Live false.
func ReadClickHouse(ch *clickhouse.DB) func(context.Context) (Report, error) {
	return func(ctx context.Context) (Report, error) {
		rows, live, err := ch.CreativeTotals(ctx)
		if err != nil || !live {
			return Report{Live: live}, err
		}
		by := make(map[uuid.UUID]Counts, len(rows))
		for id, row := range rows {
			by[id] = Counts{Impressions: row.Impressions, Clicks: row.Clicks}
		}
		return Report{Live: true, ByID: by}, nil
	}
}

// Loop гоняет проход, пока ctx не отменён. Ошибка прохода не останавливает процесс.
func (p Pass) Loop(ctx context.Context, every time.Duration) {
	p.safe(ctx)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.safe(ctx)
		}
	}
}

func (p Pass) safe(ctx context.Context) {
	if err := p.Run(ctx); err != nil {
		slog.Error("ctr pass", slog.Any("err", err))
	}
}

// Run пишет сглаженный CTR креативам кампаний ctr_based.
// Нет ClickHouse или нет таких креативов — Postgres не трогаем.
// Изменившиеся строки перечитывает этот процесс и один Fanout для пиров.
func (p Pass) Run(ctx context.Context) error {
	ids, err := p.List(ctx)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	report, err := p.Read(ctx)
	if err != nil {
		return err
	}
	if !report.Live {
		return nil
	}
	ctrs := make([]float64, len(ids))
	for i, id := range ids {
		row := report.ByID[id]
		ctrs[i] = Smooth(row.Clicks, row.Impressions)
	}
	n, err := p.Save(ctx, ids, ctrs)
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	if p.Reload != nil {
		if err := p.Reload(ctx); err != nil {
			p.notice()
			return err
		}
	}
	p.notice()
	return nil
}

func (p Pass) notice() {
	if p.Fanout != nil {
		p.Fanout()
	}
}

func listCreativeIDs(ctx context.Context) ([]uuid.UUID, error) {
	return db.Q.ListCtrCreativeIDs(ctx)
}

func saveCTR(ctx context.Context, ids []uuid.UUID, ctrs []float64) (int64, error) {
	return db.Q.SetCreativeCTR(ctx, mapping.SetCreativeCTRParams{Ids: ids, Ctrs: ctrs})
}

func fanout() {
	bus.Fanout(eventbus.Message{Entity: domain.EntityCreative, EntityID: uuid.Nil})
}
