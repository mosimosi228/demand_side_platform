package budget

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Memory — общий остаток в тестах. Два Book могут делить одну Memory.
type Memory struct {
	mu        sync.Mutex
	left      map[uuid.UUID]Row
	granted   []Ask
	returned  []Ask
	FailGrant bool
}

func NewMemory() *Memory {
	return &Memory{left: map[uuid.UUID]Row{}}
}

func (m *Memory) Put(row Row) {
	m.mu.Lock()
	m.left[row.CampaignID] = row
	m.mu.Unlock()
}

func (m *Memory) Left(id uuid.UUID) Row {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.left[id]
}

func (m *Memory) Returned() []Ask {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Ask, len(m.returned))
	copy(out, m.returned)
	return out
}

func (m *Memory) Granted() []Ask {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Ask, len(m.granted))
	copy(out, m.granted)
	return out
}

func (m *Memory) Grant(ctx context.Context, asks []Ask) ([]Ask, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailGrant {
		return nil, errGrant
	}
	out := make([]Ask, 0, len(asks))
	for _, a := range asks {
		row := m.left[a.CampaignID]
		got := Ask{CampaignID: a.CampaignID}
		got.MoneyDay = takePtr(&row.MoneyDay, a.MoneyDay)
		got.MoneyAll = takePtr(&row.MoneyAll, a.MoneyAll)
		got.ShowDay = takePtr(&row.ShowDay, a.ShowDay)
		got.ShowAll = takePtr(&row.ShowAll, a.ShowAll)
		got.ClickDay = takePtr(&row.ClickDay, a.ClickDay)
		got.ClickAll = takePtr(&row.ClickAll, a.ClickAll)
		m.left[a.CampaignID] = row
		m.granted = append(m.granted, got)
		out = append(out, got)
	}
	return out, nil
}

func takePtr(dst **int64, want int64) int64 {
	if want <= 0 || dst == nil || *dst == nil {
		return 0
	}
	have := **dst
	if have <= 0 {
		return 0
	}
	if want > have {
		want = have
	}
	left := have - want
	*dst = &left
	return want
}

func (m *Memory) Return(ctx context.Context, asks []Ask) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, a := range asks {
		row := m.left[a.CampaignID]
		addPtr(&row.MoneyDay, a.MoneyDay)
		addPtr(&row.MoneyAll, a.MoneyAll)
		addPtr(&row.ShowDay, a.ShowDay)
		addPtr(&row.ShowAll, a.ShowAll)
		addPtr(&row.ClickDay, a.ClickDay)
		addPtr(&row.ClickAll, a.ClickAll)
		m.left[a.CampaignID] = row
		m.returned = append(m.returned, a)
	}
	return nil
}

func addPtr(dst **int64, amt int64) {
	if amt <= 0 || dst == nil || *dst == nil {
		return
	}
	v := **dst + amt
	*dst = &v
}

func (m *Memory) RollDay(ctx context.Context, day time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	day = truncateDay(day)
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for id, row := range m.left {
		rowDay := truncateDay(row.Day)
		if !rowDay.Before(day) {
			continue
		}
		row.Day = day
		m.left[id] = row
		n++
	}
	return n, nil
}

func (m *Memory) SetLeft(ctx context.Context, row Row) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	m.left[row.CampaignID] = row
	m.mu.Unlock()
	return nil
}

func (m *Memory) Get(ctx context.Context, id uuid.UUID) (Row, error) {
	if err := ctx.Err(); err != nil {
		return Row{CampaignID: id}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.left[id]
	if !ok {
		return Row{CampaignID: id}, nil
	}
	return row, nil
}

func (m *Memory) List(ctx context.Context) ([]Row, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Row, 0, len(m.left))
	for _, row := range m.left {
		out = append(out, row)
	}
	return out, nil
}

func (m *Memory) Seed(ctx context.Context, day time.Time) error {
	return ctx.Err()
}

func truncateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}
