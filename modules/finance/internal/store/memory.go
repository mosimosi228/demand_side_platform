package store

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Memory хранит счета в процессе. Им пользуются тесты и проверка двух нод.
type Memory struct {
	mu     sync.Mutex
	free   map[uuid.UUID]int64
	leases map[string]*memLease
	txs    []memTx
	byKey  map[string]int
}

type memLease struct {
	Lease
}

type memTx struct {
	Tx
}

// NewMemory — пустой склад.
func NewMemory() *Memory {
	return &Memory{
		free:   map[uuid.UUID]int64{},
		leases: map[string]*memLease{},
		byKey:  map[string]int{},
	}
}

func leaseKey(node string, user uuid.UUID) string {
	return node + "|" + user.String()
}

func (m *Memory) Credit(_ context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i, ok := m.byKey[key]; ok {
		return m.viewLocked(m.txs[i].UserID, now), false, nil
	}
	m.free[user] += micros
	m.addTxLocked(memTx{Tx{
		ID: uuid.New(), UserID: user, Kind: KindCredit, Micros: micros, Key: key, Comment: comment, Created: now,
	}})
	return m.viewLocked(user, now), true, nil
}

func (m *Memory) Debit(_ context.Context, user uuid.UUID, micros int64, key, comment string, now time.Time) (Balance, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i, ok := m.byKey[key]; ok {
		return m.viewLocked(m.txs[i].UserID, now), false, nil
	}
	if m.free[user] < micros {
		return Balance{}, false, ErrInsufficient
	}
	m.free[user] -= micros
	m.addTxLocked(memTx{Tx{
		ID: uuid.New(), UserID: user, Kind: KindDebit, Micros: micros, Key: key, Comment: comment, Created: now,
	}})
	return m.viewLocked(user, now), true, nil
}

func (m *Memory) View(_ context.Context, user uuid.UUID, now time.Time) (Balance, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.viewLocked(user, now), nil
}

func (m *Memory) viewLocked(user uuid.UUID, now time.Time) Balance {
	var leased int64
	for _, row := range m.leases {
		if row.UserID == user && row.Expires.After(now) {
			leased += row.Micros
		}
	}
	return Balance{Free: m.free[user], Leased: leased}
}

func (m *Memory) TakeLease(_ context.Context, node string, user uuid.UUID, micros int64, now time.Time, ttl time.Duration) (int64, error) {
	if micros <= 0 {
		return 0, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	have := m.free[user]
	if have <= 0 {
		return 0, nil
	}
	take := micros
	if take > have {
		take = have
	}
	m.free[user] -= take
	key := leaseKey(node, user)
	row := m.leases[key]
	if row == nil {
		row = &memLease{Lease: Lease{Node: node, UserID: user}}
		m.leases[key] = row
	}
	row.Micros += take
	row.Heartbeat = now
	row.Expires = now.Add(ttl)
	return take, nil
}

func (m *Memory) Heartbeat(_ context.Context, node string, now time.Time, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, row := range m.leases {
		if row.Node == node && row.Expires.After(now) {
			row.Heartbeat = now
			row.Expires = now.Add(ttl)
		}
	}
	return nil
}

func (m *Memory) LoadLeases(_ context.Context, node string, now time.Time) ([]Lease, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Lease{}
	for _, row := range m.leases {
		if row.Node == node && row.Expires.After(now) {
			out = append(out, row.Lease)
		}
	}
	return out, nil
}

func (m *Memory) ReturnLease(_ context.Context, node string, user uuid.UUID, micros int64) error {
	if micros <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := leaseKey(node, user)
	row := m.leases[key]
	if row == nil || row.Micros < micros {
		return ErrInsufficient
	}
	row.Micros -= micros
	m.free[user] += micros
	if row.Micros == 0 {
		delete(m.leases, key)
	}
	return nil
}

func (m *Memory) Sweep(_ context.Context, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, row := range m.leases {
		if row.Expires.After(now) {
			continue
		}
		m.free[row.UserID] += row.Micros
		delete(m.leases, key)
	}
	return nil
}

func (m *Memory) Spend(_ context.Context, node string, user uuid.UUID, window time.Time, micros int64, lines []Line, key string, now time.Time) (bool, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i, ok := m.byKey[key]; ok {
		return false, m.txs[i].Micros, nil
	}
	lease := m.leases[leaseKey(node, user)]
	if lease == nil || lease.Micros < micros {
		return false, 0, ErrInsufficient
	}
	lease.Micros -= micros
	if lease.Micros == 0 {
		delete(m.leases, leaseKey(node, user))
	}
	windowCopy := window
	m.addTxLocked(memTx{Tx{
		ID: uuid.New(), UserID: user, Node: node, Kind: KindSpend, Micros: micros,
		Window: &windowCopy, Key: key, Created: now, Campaigns: append([]Line(nil), lines...),
	}})
	return true, micros, nil
}

func (m *Memory) History(_ context.Context, user uuid.UUID, limit, offset int32) ([]Tx, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := make([]Tx, 0)
	for _, row := range m.txs {
		if row.UserID == user {
			all = append(all, row.Tx)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Created.Equal(all[j].Created) {
			return all[i].ID.String() > all[j].ID.String()
		}
		return all[i].Created.After(all[j].Created)
	})
	total := int64(len(all))
	if offset < 0 {
		offset = 0
	}
	if int(offset) >= len(all) {
		return []Tx{}, total, nil
	}
	all = all[offset:]
	if limit > 0 && int(limit) < len(all) {
		all = all[:limit]
	}
	return all, total, nil
}

func (m *Memory) addTxLocked(row memTx) {
	m.byKey[row.Key] = len(m.txs)
	m.txs = append(m.txs, row)
}
