package stat

import (
	"sync"
	"time"
)

type item struct {
	snap  Snapshot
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
func (m *Memory) Put(s Snapshot) {
	if m == nil || s.BidID == "" {
		return
	}
	m.mu.Lock()
	m.data[s.BidID] = item{snap: s, until: m.now().Add(m.ttl)}
	m.mu.Unlock()
}

// Get читает живой снимок.
func (m *Memory) Get(bidID string) (Snapshot, bool) {
	if m == nil || bidID == "" {
		return Snapshot{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.data[bidID]
	if !ok {
		return Snapshot{}, false
	}
	if !it.until.After(m.now()) {
		delete(m.data, bidID)
		return Snapshot{}, false
	}
	return it.snap, true
}

// Lookup — свой store, иначе peer.
type Lookup struct {
	Local Store
	Peer  Peer
}

// Get сначала свой кэш, на промахе сосед, затем кладёт к себе.
func (l *Lookup) Get(bidID string) (Snapshot, bool) {
	if l == nil || l.Local == nil {
		return Snapshot{}, false
	}
	if s, ok := l.Local.Get(bidID); ok {
		return s, true
	}
	if l.Peer == nil {
		return Snapshot{}, false
	}
	s, ok := l.Peer.Fetch(bidID)
	if !ok {
		return Snapshot{}, false
	}
	l.Local.Put(s)
	return s, true
}

// Fetch даёт Memory как Peer.
func (m *Memory) Fetch(bidID string) (Snapshot, bool) {
	return m.Get(bidID)
}
