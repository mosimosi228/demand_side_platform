package handler

import (
	"ad-network/demand/internal/app/delivery/http/answer"
	"context"
	"fmt"
	"github.com/go-chi/render"
	"net/http"
	"sync/atomic"
	"time"
)

// Error answers unknown routes and methods that are not allowed.
var Quota = &QuotaImplementation{}
var lim = CampaignLimiter{shards: atomic.Pointer[[]*Shard]{}}

type QuotaImplementation struct{}

type Shard struct {
	remaining atomic.Int64
}
type CampaignLimiter struct {
	shards atomic.Pointer[[]*Shard]
}

func (l *CampaignLimiter) AddShard(initialBudget int64) {
	old := l.shards.Load()

	next := make([]*Shard, len(*old)+1)
	copy(next, *old)

	next[len(*old)] = &Shard{}
	next[len(*old)].remaining.Store(initialBudget)

	l.shards.Store(&next)
}

func (q *QuotaImplementation) Reserve(w http.ResponseWriter, r *http.Request) {
	s := []*Shard{}
	s1 := Shard{remaining: atomic.Int64{}}
	s1.remaining.Store(100)
	s = append(s, &s1)
	lim.shards.Store(&s)

	lim.AddShard(25)
	lim.AddShard(25)
	lim.AddShard(25)
	lim.AddShard(25)

	shards := lim.shards.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for i := 0; i < 1000; i++ {
		select {
		case <-ctx.Done():
			render.JSON(w, r, answer.OK)
			fmt.Sprintf("last %d", (*shards)[0].remaining.Load())
			return
		default:
			go func() { (*shards)[0].TryReserve(1, cancel) }()
		}
	}

	select {
	case <-ctx.Done():
		render.JSON(w, r, answer.OK)
		return
	case <-r.Context().Done():
		render.JSON(w, r, answer.OK)
		return
	}
}

func (s *Shard) TryReserve(amount int64, cancel context.CancelFunc) bool {
	start := time.Now()
	fmt.Println(s.remaining.Load())
	remaining := s.remaining.Add(-amount)

	if remaining < 0 {
		s.remaining.Add(amount)
		cancel()
		return false
	}

	_ = time.Since(start)
	return true
}
