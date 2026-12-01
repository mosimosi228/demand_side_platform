package stat

import (
	"sync"
	"time"
)

type item struct {
	snap  BidDto
	until time.Time
}

// Memory — снимок в этом процессе с TTL.
type Memory struct {
	mu   sync.Mutex
	ttl  time.Duration
	now  func() time.Time
	data map[string]item
}

// NewMemory создаёт store. ttl <= 0 даёт 30 минут.
func NewMemory(ttl time.Duration) *Memory {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &Memory{
		ttl:  ttl,
		now:  time.Now,
		data: map[string]item{},
	}
}

// Put кладёт снимок до истечения TTL.
func (m *Memory) Put(s BidDto) {
	if m == nil || s.BidID == "" {
		return
	}
	m.mu.Lock()
	m.data[s.BidID] = item{snap: s, until: m.now().Add(m.ttl)}
	m.mu.Unlock()
}

// Get читает живой снимок.
func (m *Memory) Get(bidID string) (BidDto, bool) {
	if m == nil || bidID == "" {
		return BidDto{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.data[bidID]
	if !ok {
		return BidDto{}, false
	}
	if !it.until.After(m.now()) {
		delete(m.data, bidID)
		return BidDto{}, false
	}
	return it.snap, true
}

// Drop снимает запись. 204 на кеше ресивера.
func (m *Memory) Drop(bidID string) {
	if m == nil || bidID == "" {
		return
	}
	m.mu.Lock()
	delete(m.data, bidID)
	m.mu.Unlock()
}

// Lookup — свой store, иначе peer.
type Lookup struct {
	Local Store
	Peer  Peer
}

// Get сначала свой кэш, на промахе сосед, затем кладёт к себе.
func (l *Lookup) Get(bidID string) (BidDto, bool) {
	if l == nil || l.Local == nil {
		return BidDto{}, false
	}
	if s, ok := l.Local.Get(bidID); ok {
		return s, true
	}
	if l.Peer == nil {
		return BidDto{}, false
	}
	s, ok := l.Peer.Fetch(bidID)
	if !ok {
		return BidDto{}, false
	}
	l.Local.Put(s)
	return s, true
}

// Fetch даёт Memory как Peer.
func (m *Memory) Fetch(bidID string) (BidDto, bool) {
	return m.Get(bidID)
}
