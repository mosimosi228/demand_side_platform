package budget

import (
	"context"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

// Counter — расход одного потолка для консоли. Деньги в долларах, штуки как введены.
type Counter struct {
	Kind string  `json:"kind"`
	Cap  float64 `json:"cap"`
	Used float64 `json:"used"`
	Left float64 `json:"left"`
	Held float64 `json:"held"`
}

// Snapshot — сколько уже занято из заданных лимитов кампании.
type Snapshot struct {
	CampaignID uuid.UUID `json:"campaign_id"`
	Title      string    `json:"title,omitempty"`
	Stopped    bool      `json:"stopped"`
	Counters   []Counter `json:"counters"`
}

// View собирает снимок. Без Book смотрит только leftover в Postgres.
func View(ctx context.Context, c domain.Campaign) Snapshot {
	if b := Current(); b != nil {
		return b.Snapshot(ctx, c)
	}
	row, _ := Postgres{}.Get(ctx, c.ID)
	return SnapshotOf(c, row, Quote{}, Quote{}, Quote{}, false)
}

// Snapshot считает leftover + свободные шарды + открытые удержания этого процесса.
func (b *Book) Snapshot(ctx context.Context, c domain.Campaign) Snapshot {
	row, _ := b.rowOf(c.ID)
	x := b.campUUID(c.ID)
	dayFree, allFree := Quote{}, Quote{}
	held := Quote{}
	stopped := false
	if x != nil {
		dayFree = Quote{Money: totalOf(x.moneyDay), Show: totalOf(x.showDay), Click: totalOf(x.clickDay)}
		allFree = Quote{Money: totalOf(x.moneyAll), Show: totalOf(x.showAll), Click: totalOf(x.clickAll)}
		held = Quote{Money: x.heldMoney.Load(), Show: x.heldShow.Load(), Click: x.heldClick.Load()}
		stopped = x.stopped.Load()
		c.Limits = x.caps
	}
	return SnapshotOf(c, row, dayFree, allFree, held, stopped)
}

func (b *Book) campUUID(id uuid.UUID) *camp {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.byID[id]
}

func totalOf(m *meter) int64 {
	if m == nil {
		return 0
	}
	return m.total()
}

// SnapshotOf считает «произошло» и «на удержании» раздельно.
// Left — сколько ещё можно взять (leftover + свободные шарды), без удержания.
func SnapshotOf(c domain.Campaign, row Row, dayFree, allFree, held Quote, stopped bool) Snapshot {
	s := Snapshot{CampaignID: c.ID, Title: c.Title, Stopped: stopped, Counters: []Counter{}}
	lim := c.Limits
	push := func(item Counter, ok bool) {
		if ok {
			s.Counters = append(s.Counters, item)
		}
	}
	push(countOf("money_day", lim.Set&domain.LimitMoneyDay != 0, lim.MoneyDay, true, row.MoneyDay, dayFree.Money, held.Money))
	push(countOf("show_day", lim.Set&domain.LimitShowDay != 0, lim.ShowDay, false, row.ShowDay, dayFree.Show, held.Show))
	push(countOf("click_day", lim.Set&domain.LimitClickDay != 0, lim.ClickDay, false, row.ClickDay, dayFree.Click, held.Click))
	push(countOf("money_all", lim.Set&domain.LimitMoneyAll != 0, lim.MoneyAll, true, row.MoneyAll, allFree.Money, held.Money))
	push(countOf("click_all", lim.Set&domain.LimitClickAll != 0, lim.ClickAll, false, row.ClickAll, allFree.Click, held.Click))
	push(countOf("show_all", lim.Set&domain.LimitShowAll != 0, lim.ShowAll, false, row.ShowAll, allFree.Show, held.Show))
	return s
}

func countOf(kind string, on bool, capConsole int64, money bool, leftover *int64, free, held int64) (Counter, bool) {
	if !on {
		return Counter{}, false
	}
	capU := capConsole
	if money {
		capU = DollarsToMicros(capConsole)
	}
	leftU := free
	if leftover != nil {
		leftU += *leftover
	} else if free == 0 && held == 0 {
		leftU = capU
	}
	usedU := capU - leftU - held
	if usedU < 0 {
		usedU = 0
	}
	if leftU < 0 {
		leftU = 0
	}
	out := Counter{Kind: kind, Cap: float64(capConsole)}
	if money {
		out.Used = float64(usedU) / float64(microsPerDollar)
		out.Left = float64(leftU) / float64(microsPerDollar)
		out.Held = float64(held) / float64(microsPerDollar)
		return out, true
	}
	out.Used = float64(usedU)
	out.Left = float64(leftU)
	out.Held = float64(held)
	return out, true
}
