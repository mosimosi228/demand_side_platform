package budget

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Ask — сколько процессор просит или возвращает по каждому счётчику.
type Ask struct {
	CampaignID uuid.UUID
	MoneyDay   int64
	MoneyAll   int64
	ShowDay    int64
	ShowAll    int64
	ClickDay   int64
	ClickAll   int64
}

// Row — невыданный остаток одной кампании.
type Row struct {
	CampaignID uuid.UUID
	MoneyDay   *int64
	MoneyAll   *int64
	ShowDay    *int64
	ShowAll    *int64
	ClickDay   *int64
	ClickAll   *int64
	Day        time.Time
}

// Lease — общий остаток в Postgres. Горячий путь его не вызывает.
type Lease interface {
	Grant(ctx context.Context, asks []Ask) ([]Ask, error)
	Return(ctx context.Context, asks []Ask) error
	RollDay(ctx context.Context, day time.Time) (int64, error)
	SetLeft(ctx context.Context, row Row) error
	Get(ctx context.Context, id uuid.UUID) (Row, error)
	List(ctx context.Context) ([]Row, error)
	Seed(ctx context.Context, day time.Time) error
}
