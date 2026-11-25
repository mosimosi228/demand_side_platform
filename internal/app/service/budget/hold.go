package budget

import (
	"sync"
	"time"

	"ad-network/demand/internal/domain"
)

type places struct {
	moneyDay int
	moneyAll int
	showDay  int
	showAll  int
	clickDay int
	clickAll int
}

type slot struct {
	key       Key
	bitID     uint32
	day       time.Time
	payment   domain.Payment
	quote     Quote
	openMoney int64
	openShow  int64
	openClick int64
	until     int64
	seenWin   bool
	seenLoss  bool
	seenShow  bool
	seenClick bool
	closed    bool
	place     places
}

type ring struct {
	mu   sync.Mutex
	by   map[string]*slot
	when map[int64][]string
}

func newRing() *ring {
	return &ring{
		by:   map[string]*slot{},
		when: map[int64][]string{},
	}
}

func (r *ring) get(k Key) *slot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.by[k.String()]
}

func (r *ring) put(s *slot) {
	id := s.key.String()
	r.mu.Lock()
	r.by[id] = s
	r.when[s.until] = append(r.when[s.until], id)
	r.mu.Unlock()
}

func (r *ring) drop(k Key) {
	r.mu.Lock()
	delete(r.by, k.String())
	r.mu.Unlock()
}

func (r *ring) open() []*slot {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*slot, 0, len(r.by))
	for _, s := range r.by {
		if s == nil || s.closed {
			continue
		}
		if s.openMoney == 0 && s.openShow == 0 && s.openClick == 0 {
			continue
		}
		out = append(out, s)
	}
	return out
}

func (r *ring) held(bit uint32) Quote {
	r.mu.Lock()
	defer r.mu.Unlock()
	var q Quote
	for _, s := range r.by {
		if s == nil || s.bitID != bit || s.closed {
			continue
		}
		q.Money += s.openMoney
		q.Show += s.openShow
		q.Click += s.openClick
	}
	return q
}

func (r *ring) due(now int64) []*slot {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*slot
	for sec, ids := range r.when {
		if sec > now {
			continue
		}
		for _, id := range ids {
			s := r.by[id]
			if s == nil || s.until > now {
				continue
			}
			out = append(out, s)
		}
		delete(r.when, sec)
	}
	return out
}
