package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	KindCredit = "credit"
	KindDebit  = "debit"
	KindSpend  = "spend"
)

// ErrInsufficient — свободного остатка меньше, чем просит списание.
var ErrInsufficient = errors.New("insufficient")

// Balance — свободный остаток и деньги, которые уже забраны нодами.
type Balance struct {
	Free   int64
	Leased int64
}

// Total — деньги, которые ещё не проведены как расход.
func (b Balance) Total() int64 {
	return b.Free + b.Leased
}

// Line — сумма одной кампании внутри минутной проводки.
type Line struct {
	Campaign uuid.UUID
	Micros   int64
}

// Tx — проводка истории.
type Tx struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Node      string
	Kind      string
	Micros    int64
	Window    *time.Time
	Key       string
	Comment   string
	Created   time.Time
	Campaigns []Line
}

// Lease — порция одной ноды.
type Lease struct {
	Node      string
	UserID    uuid.UUID
	Micros    int64
	Heartbeat time.Time
	Expires   time.Time
}

// Store — счета, порции и проводки. Горячий путь его не вызывает.
type Store interface {
	Credit(ctx context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error)
	Debit(ctx context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error)
	View(ctx context.Context, user uuid.UUID, now time.Time) (Balance, error)
	TakeLease(ctx context.Context, node string, user uuid.UUID, micros int64, now time.Time, ttl time.Duration) (int64, error)
	Heartbeat(ctx context.Context, node string, now time.Time, ttl time.Duration) error
	LoadLeases(ctx context.Context, node string, now time.Time) ([]Lease, error)
	ReturnLease(ctx context.Context, node string, user uuid.UUID, micros int64) error
	Sweep(ctx context.Context, now time.Time) error
	Spend(ctx context.Context, node string, user uuid.UUID, window time.Time, micros int64, lines []Line, key string, now time.Time) (bool, int64, error)
	History(ctx context.Context, user uuid.UUID, limit, offset int32) ([]Tx, int64, error)
}
