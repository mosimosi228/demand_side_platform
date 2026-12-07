package store

import (
	"context"
	"errors"
	"time"

	findb "ad-network/demand/modules/finance/internal/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mosimosi228/kit/postgres"
)

// Postgres пишет счета в ту же базу, что и DSP, отдельными запросами sqlc.
type Postgres struct {
	pool *postgres.Pool
}

// NewPostgres берёт уже открытый пул процесса.
func NewPostgres(pool *postgres.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) tx(ctx context.Context, fn func(*findb.Queries) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = fn(findb.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Postgres) Credit(ctx context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error) {
	applied := false
	err := p.tx(ctx, func(q *findb.Queries) error {
		if _, err := q.GetTransactionByKey(ctx, key); err == nil {
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := q.AddFree(ctx, findb.AddFreeParams{UserID: user, FreeMicros: micros}); err != nil {
			return err
		}
		if _, err := q.InsertTransaction(ctx, findb.InsertTransactionParams{
			ID:             uuid.New(),
			UserID:         user,
			Kind:           KindCredit,
			AmountMicros:   micros,
			IdempotencyKey: key,
			Comment:        textPtr(comment),
		}); err != nil {
			return err
		}
		applied = true
		_ = now
		return nil
	})
	if err != nil {
		return Balance{}, false, err
	}
	view, err := p.View(ctx, user, now)
	return view, applied, err
}

func (p *Postgres) Debit(ctx context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error) {
	applied := false
	err := p.tx(ctx, func(q *findb.Queries) error {
		if _, err := q.GetTransactionByKey(ctx, key); err == nil {
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := q.SubFree(ctx, findb.SubFreeParams{UserID: user, FreeMicros: micros}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInsufficient
			}
			return err
		}
		if _, err := q.InsertTransaction(ctx, findb.InsertTransactionParams{
			ID:             uuid.New(),
			UserID:         user,
			Kind:           KindDebit,
			AmountMicros:   micros,
			IdempotencyKey: key,
			Comment:        textPtr(comment),
		}); err != nil {
			return err
		}
		applied = true
		return nil
	})
	if err != nil {
		return Balance{}, false, err
	}
	view, err := p.View(ctx, user, now)
	return view, applied, err
}

func (p *Postgres) View(ctx context.Context, user uuid.UUID, now time.Time) (Balance, error) {
	q := findb.New(p.pool)
	free := int64(0)
	row, err := q.GetAccount(ctx, user)
	if err == nil && row != nil {
		free = row.FreeMicros
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Balance{}, err
	}
	leased, err := q.SumLeases(ctx, findb.SumLeasesParams{UserID: user, ExpiresAt: now})
	if err != nil {
		return Balance{}, err
	}
	return Balance{Free: free, Leased: leased}, nil
}

func (p *Postgres) TakeLease(ctx context.Context, node string, user uuid.UUID, micros int64, now time.Time, ttl time.Duration) (int64, error) {
	if micros <= 0 {
		return 0, nil
	}
	var taken int64
	err := p.tx(ctx, func(q *findb.Queries) error {
		account, err := q.GetAccount(ctx, user)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && (account == nil || account.FreeMicros <= 0)) {
			return nil
		}
		if err != nil {
			return err
		}
		take := micros
		if take > account.FreeMicros {
			take = account.FreeMicros
		}
		if _, err = q.SubFree(ctx, findb.SubFreeParams{UserID: user, FreeMicros: take}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return err
		}
		expires := now.Add(ttl)
		_, err = q.GetLease(ctx, findb.GetLeaseParams{Node: node, UserID: user})
		if errors.Is(err, pgx.ErrNoRows) {
			_, err = q.InsertLease(ctx, findb.InsertLeaseParams{
				ID: uuid.New(), Node: node, UserID: user, Micros: take, HeartbeatAt: now, ExpiresAt: expires,
			})
		} else if err == nil {
			_, err = q.AddLeaseMicros(ctx, findb.AddLeaseMicrosParams{
				Node: node, UserID: user, Micros: take, HeartbeatAt: now, ExpiresAt: expires,
			})
		}
		if err != nil {
			return err
		}
		taken = take
		return nil
	})
	return taken, err
}

func (p *Postgres) Heartbeat(ctx context.Context, node string, now time.Time, ttl time.Duration) error {
	return findb.New(p.pool).HeartbeatNode(ctx, findb.HeartbeatNodeParams{
		Node: node, HeartbeatAt: now, ExpiresAt: now.Add(ttl),
	})
}

func (p *Postgres) LoadLeases(ctx context.Context, node string, now time.Time) ([]Lease, error) {
	rows, err := findb.New(p.pool).ListNodeLeases(ctx, findb.ListNodeLeasesParams{Node: node, ExpiresAt: now})
	if err != nil {
		return nil, err
	}
	out := make([]Lease, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, Lease{
			Node: row.Node, UserID: row.UserID, Micros: row.Micros, Heartbeat: row.HeartbeatAt, Expires: row.ExpiresAt,
		})
	}
	return out, nil
}

func (p *Postgres) ReturnLease(ctx context.Context, node string, user uuid.UUID, micros int64) error {
	if micros <= 0 {
		return nil
	}
	return p.tx(ctx, func(q *findb.Queries) error {
		left, err := q.SubLeaseMicros(ctx, findb.SubLeaseMicrosParams{Node: node, UserID: user, Micros: micros})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInsufficient
		}
		if err != nil {
			return err
		}
		if _, err = q.AddFree(ctx, findb.AddFreeParams{UserID: user, FreeMicros: micros}); err != nil {
			return err
		}
		if left == 0 {
			return q.DeleteLease(ctx, findb.DeleteLeaseParams{Node: node, UserID: user})
		}
		return nil
	})
}

func (p *Postgres) Sweep(ctx context.Context, now time.Time) error {
	return p.tx(ctx, func(q *findb.Queries) error {
		rows, err := q.DeleteExpiredLeases(ctx, now)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if row == nil || row.Micros == 0 {
				continue
			}
			if _, err = q.AddFree(ctx, findb.AddFreeParams{UserID: row.UserID, FreeMicros: row.Micros}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (p *Postgres) Spend(ctx context.Context, node string, user uuid.UUID, window time.Time, micros int64, lines []Line, key string, now time.Time) (bool, int64, error) {
	applied := false
	stored := int64(0)
	err := p.tx(ctx, func(q *findb.Queries) error {
		if row, err := q.GetTransactionByKey(ctx, key); err == nil && row != nil {
			stored = row.AmountMicros
			return nil
		} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		left, err := q.SubLeaseMicros(ctx, findb.SubLeaseMicrosParams{Node: node, UserID: user, Micros: micros})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInsufficient
		}
		if err != nil {
			return err
		}
		stored = micros
		if left == 0 {
			if err = q.DeleteLease(ctx, findb.DeleteLeaseParams{Node: node, UserID: user}); err != nil {
				return err
			}
		}
		id := uuid.New()
		windowCopy := window
		if _, err = q.InsertTransaction(ctx, findb.InsertTransactionParams{
			ID: id, UserID: user, Node: &node, Kind: KindSpend, AmountMicros: micros,
			WindowStart: &windowCopy, IdempotencyKey: key,
		}); err != nil {
			return err
		}
		for _, line := range lines {
			if line.Micros <= 0 {
				continue
			}
			if err = q.InsertTransactionCampaign(ctx, findb.InsertTransactionCampaignParams{
				TransactionID: id, CampaignID: line.Campaign, AmountMicros: line.Micros,
			}); err != nil {
				return err
			}
		}
		applied = true
		_ = now
		return nil
	})
	return applied, stored, err
}

func (p *Postgres) History(ctx context.Context, user uuid.UUID, limit, offset int32) ([]Tx, int64, error) {
	q := findb.New(p.pool)
	total, err := q.CountTransactions(ctx, user)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.ListTransactions(ctx, findb.ListTransactionsParams{UserID: user, Limit: limit, Offset: offset})
	if err != nil {
		return nil, 0, err
	}
	out := make([]Tx, 0, len(rows))
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, txOf(row))
		ids = append(ids, row.ID)
	}
	if len(ids) == 0 {
		return out, total, nil
	}
	lines, err := q.ListTransactionCampaigns(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	byID := map[uuid.UUID][]Line{}
	for _, line := range lines {
		if line == nil {
			continue
		}
		byID[line.TransactionID] = append(byID[line.TransactionID], Line{Campaign: line.CampaignID, Micros: line.AmountMicros})
	}
	for i := range out {
		out[i].Campaigns = byID[out[i].ID]
	}
	return out, total, nil
}

func txOf(row *findb.FinanceTransaction) Tx {
	item := Tx{
		ID: row.ID, UserID: row.UserID, Kind: row.Kind, Micros: row.AmountMicros,
		Key: row.IdempotencyKey, Window: row.WindowStart, Created: row.CreatedAt,
	}
	if row.Node != nil {
		item.Node = *row.Node
	}
	if row.Comment != nil {
		item.Comment = *row.Comment
	}
	return item
}

func textPtr(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}
