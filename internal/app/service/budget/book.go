package budget

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/expiry"
	"github.com/google/uuid"
)

type camp struct {
	bitID     uint32
	id        uuid.UUID
	payment   domain.Payment
	caps      domain.Limits
	pause     atomic.Bool
	taking    atomic.Int32
	stopped   atomic.Bool
	moneyDay  *meter
	moneyAll  *meter
	showDay   *meter
	showAll   *meter
	clickDay  *meter
	clickAll  *meter
	tookMoney atomic.Int64
	tookShow  atomic.Int64
	tookClick atomic.Int64
	heldMoney atomic.Int64
	heldShow  atomic.Int64
	heldClick atomic.Int64
	zone      string
	shardDay  time.Time
}

func (c *camp) freeze() {
	c.pause.Store(true)
	for c.taking.Load() != 0 {
		runtime.Gosched()
	}
}

func (c *camp) unfreeze() {
	c.pause.Store(false)
}

// Book — шарды, удержания и тик одного сервера.
type Book struct {
	settings Settings
	lease    Lease
	mu       sync.Mutex
	camps    map[uint32]*camp
	byID     map[uuid.UUID]*camp
	holds    *expiry.Wheel[string, slot]
	clock    time.Time
	day      time.Time
}

// New собирает пустой Book. Open читает остаток до приёма бидов.
func New(settings Settings, lease Lease) *Book {
	settings = settings.withDefaults()
	now := time.Now().In(settings.DayLocation)
	return &Book{
		settings: settings,
		lease:    lease,
		camps:    map[uint32]*camp{},
		byID:     map[uuid.UUID]*camp{},
		holds:    expiry.New[string, slot](256, settings.LossTTL+settings.WinTTL, holdKey, now.Unix()),
		clock:    now,
		day:      truncateDay(now),
	}
}

// DayLocation — пояс полночи кампаний без своего пояса.
func (b *Book) DayLocation() *time.Location {
	if b == nil || b.settings.DayLocation == nil {
		return time.UTC
	}
	return b.settings.DayLocation
}

func (b *Book) Now() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.clock
}

// Advance двигает часы в тестах.
func (b *Book) Advance(d time.Duration) {
	b.mu.Lock()
	b.clock = b.clock.Add(d)
	now := b.clock
	b.mu.Unlock()
	b.syncClock(now)
}

// SetTime ставит часы. День, который уже сброшен, вперёд не двигает:
// иначе тик в полночь видит сегодня и RollDay не вызывает.
// Шаг назад (тесты) приравнивает сброшенный день к часам.
func (b *Book) SetTime(t time.Time) {
	t = t.In(b.settings.DayLocation)
	day := truncateDay(t)
	b.mu.Lock()
	b.clock = t
	if b.day.IsZero() || !day.After(b.day) {
		b.day = day
	}
	b.mu.Unlock()
	b.syncClock(t)
}

func (b *Book) syncClock(now time.Time) {
	if b == nil || b.holds == nil {
		return
	}
	b.holds.Sync(now.Unix())
}

func (b *Book) today() time.Time {
	return truncateDay(b.Now().In(b.settings.DayLocation))
}

// Open читает остаток и ставит биты до приёма трафика.
func (b *Book) Open(ctx context.Context, campaigns []domain.Campaign) error {
	if b.lease != nil {
		if err := b.lease.Seed(ctx, b.today()); err != nil {
			return err
		}
	}
	for _, c := range campaigns {
		b.Apply(c)
		b.ensureLeft(ctx, c)
	}
	// New уже поставил сегодняшний день. Если процесс пропустил полночь,
	// budget_day в leftover всё ещё вчерашний — rollDay смотрит его, только когда курсор позади.
	b.mu.Lock()
	b.day = time.Time{}
	b.mu.Unlock()
	b.markStopped()
	if err := b.rollDay(ctx, b.Now()); err != nil {
		return err
	}
	b.Tick(ctx)
	return nil
}

// Apply обновляет потолки кампании. Поднятие добавляет разницу в leftover.
func (b *Book) Apply(c domain.Campaign) {
	b.mu.Lock()
	old := b.camps[c.BitID]
	var oldCaps domain.Limits
	prevZone := ""
	existed := old != nil
	if old != nil {
		oldCaps = old.caps
		prevZone = old.zone
	}
	camp := b.ensureLocked(c)
	camp.zone = c.Zone
	camp.payment = c.Payment
	camp.caps = c.Limits
	b.rebuildMeters(camp, c)
	b.mu.Unlock()
	if old != nil && b.lease != nil {
		b.syncLeft(context.Background(), oldCaps, c)
	}
	if existed && prevZone != c.Zone {
		_ = b.alignZone(context.Background(), camp, b.Now())
	}
	b.refreshStop(camp)
}

func (b *Book) ApplyAll(campaigns []domain.Campaign) {
	seen := map[uint32]struct{}{}
	ctx := context.Background()
	for _, c := range campaigns {
		seen[c.BitID] = struct{}{}
		b.Apply(c)
		b.ensureLeft(ctx, c)
	}
	b.mu.Lock()
	for id := range b.camps {
		if _, ok := seen[id]; !ok {
			delete(b.byID, b.camps[id].id)
			delete(b.camps, id)
		}
	}
	b.mu.Unlock()
	b.Tick(ctx)
}

func (b *Book) ensureLocked(c domain.Campaign) *camp {
	if x, ok := b.camps[c.BitID]; ok {
		return x
	}
	x := &camp{bitID: c.BitID, id: c.ID, payment: c.Payment, caps: c.Limits}
	b.camps[c.BitID] = x
	b.byID[c.ID] = x
	b.rebuildMeters(x, c)
	return x
}

func (b *Book) rebuildMeters(x *camp, c domain.Campaign) {
	n := b.settings.Shards
	unit := Micros(c.CPM)
	if unit < 1 {
		unit = 1
	}
	x.moneyDay = meterIf(c.Limits.Set&domain.LimitMoneyDay != 0, x.moneyDay, n, unit, true)
	x.moneyAll = meterIf(c.Limits.Set&domain.LimitMoneyAll != 0, x.moneyAll, n, unit, false)
	x.showDay = meterIf(c.Limits.Set&domain.LimitShowDay != 0, x.showDay, n, 1, true)
	x.showAll = meterIf(c.Limits.Set&domain.LimitShowAll != 0, x.showAll, n, 1, false)
	x.clickDay = meterIf(c.Limits.Set&domain.LimitClickDay != 0, x.clickDay, n, 1, true)
	x.clickAll = meterIf(c.Limits.Set&domain.LimitClickAll != 0, x.clickAll, n, 1, false)
}

func meterIf(on bool, old *meter, n int, unit int64, daily bool) *meter {
	if !on {
		if old != nil {
			old.dump()
		}
		return nil
	}
	if old == nil {
		return newMeter(n, unit, daily)
	}
	old.setUnit(unit)
	return old
}

func (b *Book) syncLeft(ctx context.Context, old domain.Limits, c domain.Campaign) {
	if b.lease == nil {
		return
	}
	row, _ := b.rowOf(c.ID)
	row.CampaignID = c.ID
	if row.Day.IsZero() {
		row.Day = civilUTC(b.Now().In(b.location(c.Zone)))
	}
	row.MoneyDay = shiftMoney(old.Set&domain.LimitMoneyDay != 0, old.MoneyDay, c.Limits.Set&domain.LimitMoneyDay != 0, c.Limits.MoneyDay, row.MoneyDay)
	row.MoneyAll = shiftMoney(old.Set&domain.LimitMoneyAll != 0, old.MoneyAll, c.Limits.Set&domain.LimitMoneyAll != 0, c.Limits.MoneyAll, row.MoneyAll)
	row.ShowDay = shiftCount(old.Set&domain.LimitShowDay != 0, old.ShowDay, c.Limits.Set&domain.LimitShowDay != 0, c.Limits.ShowDay, row.ShowDay)
	row.ShowAll = shiftCount(old.Set&domain.LimitShowAll != 0, old.ShowAll, c.Limits.Set&domain.LimitShowAll != 0, c.Limits.ShowAll, row.ShowAll)
	row.ClickDay = shiftCount(old.Set&domain.LimitClickDay != 0, old.ClickDay, c.Limits.Set&domain.LimitClickDay != 0, c.Limits.ClickDay, row.ClickDay)
	row.ClickAll = shiftCount(old.Set&domain.LimitClickAll != 0, old.ClickAll, c.Limits.Set&domain.LimitClickAll != 0, c.Limits.ClickAll, row.ClickAll)
	_ = b.lease.SetLeft(ctx, row)
}

func (b *Book) rowOf(id uuid.UUID) (Row, error) {
	if b.lease == nil {
		return Row{CampaignID: id, Day: b.today()}, nil
	}
	row, err := b.lease.Get(context.Background(), id)
	if err != nil {
		return Row{CampaignID: id, Day: b.today()}, err
	}
	if row.CampaignID == uuid.Nil {
		row.CampaignID = id
	}
	if row.Day.IsZero() {
		row.Day = b.today()
	}
	return row, nil
}

func shiftMoney(had bool, oldCap int64, has bool, newCap int64, left *int64) *int64 {
	if !has {
		return nil
	}
	neu := DollarsToMicros(newCap)
	if !had || left == nil {
		return &neu
	}
	old := DollarsToMicros(oldCap)
	cur := *left
	if neu >= old {
		v := cur + (neu - old)
		return &v
	}
	v := cur - (old - neu)
	if v < 0 {
		v = 0
	}
	return &v
}

func shiftCount(had bool, oldCap int64, has bool, newCap int64, left *int64) *int64 {
	if !has {
		return nil
	}
	if !had || left == nil {
		v := newCap
		return &v
	}
	cur := *left
	if newCap >= oldCap {
		v := cur + (newCap - oldCap)
		return &v
	}
	v := cur - (oldCap - newCap)
	if v < 0 {
		v = 0
	}
	return &v
}

// ensureLeft заполняет пустой leftover заданных лимитов полным потолком.
// Нулевой leftover (уже потрачено) не трогает. Без строки в Postgres — как при первом Seed.
func (b *Book) ensureLeft(ctx context.Context, c domain.Campaign) {
	if b.lease == nil {
		return
	}
	row, err := b.rowOf(c.ID)
	if err != nil {
		return
	}
	row.CampaignID = c.ID
	if row.Day.IsZero() {
		row.Day = b.today()
	}
	changed := false
	fillMoney := func(on bool, cap int64, dst **int64) {
		if !on || *dst != nil {
			return
		}
		v := DollarsToMicros(cap)
		*dst = &v
		changed = true
	}
	fillCount := func(on bool, cap int64, dst **int64) {
		if !on || *dst != nil {
			return
		}
		v := cap
		*dst = &v
		changed = true
	}
	fillMoney(c.Limits.Set&domain.LimitMoneyDay != 0, c.Limits.MoneyDay, &row.MoneyDay)
	fillMoney(c.Limits.Set&domain.LimitMoneyAll != 0, c.Limits.MoneyAll, &row.MoneyAll)
	fillCount(c.Limits.Set&domain.LimitShowDay != 0, c.Limits.ShowDay, &row.ShowDay)
	fillCount(c.Limits.Set&domain.LimitShowAll != 0, c.Limits.ShowAll, &row.ShowAll)
	fillCount(c.Limits.Set&domain.LimitClickDay != 0, c.Limits.ClickDay, &row.ClickDay)
	fillCount(c.Limits.Set&domain.LimitClickAll != 0, c.Limits.ClickAll, &row.ClickAll)
	if changed {
		_ = b.lease.SetLeft(ctx, row)
	}
}

// Stopped — локальный бит. Чужой Book той же кампании не смотрит сюда.
func (b *Book) Stopped(bitID uint32) bool {
	b.mu.Lock()
	c := b.camps[bitID]
	b.mu.Unlock()
	if c == nil {
		return false
	}
	return c.stopped.Load()
}

// Take занимает полную цену и штуки. Один несработавший счётчик откатывает остальные.
func (b *Book) Take(key Key, q Quote) bool {
	if q.Empty() {
		return true
	}
	if !key.Ok() {
		return false
	}
	c := b.campOf(q)
	for i := 0; i < 32; i++ {
		if c.pause.Load() {
			runtime.Gosched()
			continue
		}
		c.taking.Add(1)
		if c.pause.Load() {
			c.taking.Add(-1)
			runtime.Gosched()
			continue
		}
		ok := b.occupy(c, key, q)
		c.taking.Add(-1)
		if !ok {
			c.stopped.Store(true)
		}
		return ok
	}
	c.stopped.Store(true)
	return false
}

func (b *Book) campOf(q Quote) *camp {
	b.mu.Lock()
	defer b.mu.Unlock()
	if x, ok := b.camps[q.BitID]; ok {
		return x
	}
	return b.ensureLocked(domain.Campaign{
		BitID:   q.BitID,
		ID:      q.CampID,
		Payment: q.Payment,
		Limits:  q.Limits,
		CPM:     float64(q.Money) / 1000,
	})
}

type grab struct {
	m    *meter
	idx  int
	need int64
	ok   bool
	skip bool
}

func (b *Book) occupy(c *camp, key Key, q Quote) bool {
	if _, ok := b.holds.Get(key.String()); ok {
		return true
	}
	place, ok := b.occupyMeters(c, q)
	if !ok {
		return false
	}
	now := b.Now().Unix()
	until := now + int64(b.settings.LossTTL.Seconds())
	if until <= now {
		until = now + 1
	}
	s := slot{
		key:       key,
		bitID:     c.bitID,
		day:       b.today(),
		payment:   q.Payment,
		quote:     q,
		openMoney: q.Money,
		openShow:  q.Show,
		openClick: q.Click,
		until:     until,
		place:     place,
	}
	if !b.holds.Put(key.String(), s, until) {
		b.refund(c, place, q.Money, q.Show, q.Click)
		return true
	}
	if q.Money > 0 {
		c.tookMoney.Add(q.Money)
		c.heldMoney.Add(q.Money)
	}
	if q.Show > 0 {
		c.tookShow.Add(q.Show)
		c.heldShow.Add(q.Show)
	}
	if q.Click > 0 {
		c.tookClick.Add(q.Click)
		c.heldClick.Add(q.Click)
	}
	return true
}

func (b *Book) occupyMeters(c *camp, q Quote) (places, bool) {
	if q.Money > 0 {
		if c.moneyDay != nil {
			c.moneyDay.setUnit(q.Money)
		}
		if c.moneyAll != nil {
			c.moneyAll.setUnit(q.Money)
		}
	}
	place := places{-1, -1, -1, -1, -1, -1}
	var gs []grab
	push := func(m *meter, need int64, use bool) grab {
		if !use {
			return grab{skip: true}
		}
		if m == nil {
			return grab{ok: false}
		}
		i, ok := m.take(need)
		return grab{m: m, idx: i, need: need, ok: ok}
	}
	gs = append(gs,
		push(c.moneyDay, q.Money, q.usesMoneyDay()),
		push(c.moneyAll, q.Money, q.usesMoneyAll()),
		push(c.showDay, q.Show, q.usesShowDay()),
		push(c.showAll, q.Show, q.usesShowAll()),
		push(c.clickDay, q.Click, q.usesClickDay()),
		push(c.clickAll, q.Click, q.usesClickAll()),
	)
	for _, g := range gs {
		if g.skip {
			continue
		}
		if !g.ok {
			for _, x := range gs {
				if x.skip || !x.ok {
					continue
				}
				x.m.give(x.idx, x.need)
			}
			return place, false
		}
	}
	if !gs[0].skip {
		place.moneyDay = gs[0].idx
	}
	if !gs[1].skip {
		place.moneyAll = gs[1].idx
	}
	if !gs[2].skip {
		place.showDay = gs[2].idx
	}
	if !gs[3].skip {
		place.showAll = gs[3].idx
	}
	if !gs[4].skip {
		place.clickDay = gs[4].idx
	}
	if !gs[5].skip {
		place.clickAll = gs[5].idx
	}
	return place, true
}

func (b *Book) refund(c *camp, place places, money, show, click int64) {
	if c == nil {
		return
	}
	if money > 0 {
		if c.moneyDay != nil {
			c.moneyDay.give(place.moneyDay, money)
		}
		if c.moneyAll != nil {
			c.moneyAll.give(place.moneyAll, money)
		}
	}
	if show > 0 {
		if c.showDay != nil {
			c.showDay.give(place.showDay, show)
		}
		if c.showAll != nil {
			c.showAll.give(place.showAll, show)
		}
	}
	if click > 0 {
		if c.clickDay != nil {
			c.clickDay.give(place.clickDay, click)
		}
		if c.clickAll != nil {
			c.clickAll.give(place.clickAll, click)
		}
	}
}

func addHeld(c *camp, money, show, click int64) {
	if c == nil {
		return
	}
	if money != 0 {
		c.heldMoney.Add(money)
	}
	if show != 0 {
		c.heldShow.Add(show)
	}
	if click != 0 {
		c.heldClick.Add(click)
	}
}

type giveBack struct {
	bit   uint32
	day   time.Time
	place places
	money int64
	show  int64
	click int64
}

func (b *Book) campBit(bit uint32) *camp {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.camps[bit]
}

func (b *Book) winUntil() int64 {
	return b.Now().Unix() + int64(b.settings.WinTTL.Seconds())
}

// ExtendWin переносит срок. Суммы не меняет.
func (b *Book) ExtendWin(key Key) {
	if !key.Ok() {
		return
	}
	until := b.winUntil()
	b.holds.Update(key.String(), func(s *slot, cur int64) (int64, bool) {
		if s.seenWin {
			return cur, true
		}
		s.seenWin = true
		s.until = until
		return until, true
	})
}

// Release возвращает открытый остаток на шарды, если день ещё сегодняшний.
func (b *Book) Release(key Key) {
	if !key.Ok() {
		return
	}
	today := b.today()
	until := b.winUntil()
	var back *giveBack
	b.holds.Update(key.String(), func(s *slot, cur int64) (int64, bool) {
		if s.seenLoss {
			return cur, true
		}
		s.seenLoss = true
		if s.openMoney == 0 && s.openShow == 0 && s.openClick == 0 {
			s.until = until
			return until, true
		}
		back = &giveBack{
			bit: s.bitID, day: s.day, place: s.place,
			money: s.openMoney, show: s.openShow, click: s.openClick,
		}
		s.openMoney, s.openShow, s.openClick = 0, 0, 0
		s.until = until
		return until, true
	})
	b.give(back, today)
}

func (b *Book) give(back *giveBack, today time.Time) {
	if back == nil {
		return
	}
	c := b.campBit(back.bit)
	addHeld(c, -back.money, -back.show, -back.click)
	if c != nil && sameDay(back.day, today) {
		b.refund(c, back.place, back.money, back.show, back.click)
		b.refreshStop(c)
	}
}

func sameDay(a, b time.Time) bool {
	return truncateDay(a).Equal(truncateDay(b))
}

// CommitShow закрывает показ и, при оплате за показ, деньги.
func (b *Book) CommitShow(key Key) {
	b.commit(key, true)
}

// CommitClick закрывает клик и, при оплате за клик, деньги.
func (b *Book) CommitClick(key Key) {
	b.commit(key, false)
}

func (b *Book) commit(key Key, show bool) {
	if !key.Ok() {
		return
	}
	until := b.winUntil()
	const (
		actMiss = iota
		actSeen
		actClosed
		actDone
	)
	act := actMiss
	var bit uint32
	var money, nShow, nClick int64
	found := b.holds.Update(key.String(), func(s *slot, cur int64) (int64, bool) {
		seen := s.seenClick
		if show {
			seen = s.seenShow
		}
		if seen {
			act = actSeen
			return cur, true
		}
		if s.closed {
			act = actClosed
			return cur, true
		}
		act = actDone
		bit = s.bitID
		if show {
			s.seenShow = true
			nShow = s.openShow
			s.openShow = 0
			if s.payment == domain.PaymentPerShow {
				money = s.openMoney
				s.openMoney = 0
			}
		} else {
			s.seenClick = true
			nClick = s.openClick
			s.openClick = 0
			if s.payment == domain.PaymentPerClick {
				money = s.openMoney
				s.openMoney = 0
			}
		}
		s.until = until
		return until, true
	})
	if !found || act == actClosed {
		b.late(key, show, !show)
		return
	}
	if act == actDone {
		addHeld(b.campBit(bit), -money, -nShow, -nClick)
	}
}

func (b *Book) late(key Key, show, click bool) {
	if !key.Ok() {
		return
	}
	today := b.today()
	until := b.winUntil()
	var q Quote
	var bit uint32
	proceed := false
	found := b.holds.Update(key.String(), func(s *slot, cur int64) (int64, bool) {
		if (show && s.seenShow) || (click && s.seenClick) {
			return cur, true
		}
		if !sameDay(s.day, today) {
			if show {
				s.seenShow = true
			}
			if click {
				s.seenClick = true
			}
			return cur, true
		}
		q = s.quote
		bit = s.bitID
		proceed = true
		return cur, true
	})
	if !found || !proceed {
		return
	}
	if show {
		q.Click = 0
		if q.Payment != domain.PaymentPerShow {
			q.Money = 0
		}
	}
	if click {
		q.Show = 0
		if q.Payment != domain.PaymentPerClick {
			q.Money = 0
		}
	}
	c := b.campBit(bit)
	if c == nil {
		return
	}
	place, ok := b.occupyMeters(c, q)
	if !ok {
		c.stopped.Store(true)
		return
	}
	won := false
	b.holds.Update(key.String(), func(s *slot, cur int64) (int64, bool) {
		if (show && s.seenShow) || (click && s.seenClick) {
			return cur, true
		}
		if show {
			s.seenShow = true
		}
		if click {
			s.seenClick = true
		}
		s.until = until
		won = true
		return until, true
	})
	if !won {
		b.refund(c, place, q.Money, q.Show, q.Click)
	}
}

func (b *Book) refreshStop(c *camp) {
	if c == nil {
		return
	}
	if b.canPay(c) {
		c.stopped.Store(false)
		return
	}
	c.stopped.Store(true)
}

func (b *Book) canPay(c *camp) bool {
	if c.moneyDay != nil && c.moneyDay.live(c.moneyDay.unit.Load()) == 0 {
		return false
	}
	if c.moneyAll != nil && c.moneyAll.live(c.moneyAll.unit.Load()) == 0 {
		return false
	}
	if c.showDay != nil && c.showDay.live(1) == 0 {
		return false
	}
	if c.showAll != nil && c.showAll.live(1) == 0 {
		return false
	}
	if c.clickDay != nil && c.clickDay.live(1) == 0 {
		return false
	}
	if c.clickAll != nil && c.clickAll.live(1) == 0 {
		return false
	}
	return true
}

func (b *Book) markStopped() {
	b.mu.Lock()
	camps := make([]*camp, 0, len(b.camps))
	for _, c := range b.camps {
		camps = append(camps, c)
	}
	b.mu.Unlock()
	for _, c := range camps {
		b.refreshStop(c)
	}
}

// Free — сумма на свободных шардах. Удержания сюда не входят.
func (b *Book) Free(bitID uint32) Quote {
	c := b.campBit(bitID)
	if c == nil {
		return Quote{}
	}
	q := Quote{BitID: bitID}
	if c.moneyDay != nil {
		q.Money = c.moneyDay.total()
	} else if c.moneyAll != nil {
		q.Money = c.moneyAll.total()
	}
	if c.showDay != nil {
		q.Show = c.showDay.total()
	} else if c.showAll != nil {
		q.Show = c.showAll.total()
	}
	if c.clickDay != nil {
		q.Click = c.clickDay.total()
	} else if c.clickAll != nil {
		q.Click = c.clickAll.total()
	}
	return q
}

// LiveMoney — сколько шардов денег покрывают одну ставку.
func (b *Book) LiveMoney(bitID uint32) int {
	c := b.campBit(bitID)
	if c == nil {
		return 0
	}
	m := c.moneyDay
	if m == nil {
		m = c.moneyAll
	}
	if m == nil {
		return 0
	}
	return m.live(m.unit.Load())
}

// OpenHold — сколько ещё открыто в удержании.
func (b *Book) OpenHold(key Key) Quote {
	s, ok := b.holds.Get(key.String())
	if !ok {
		return Quote{}
	}
	return Quote{Money: s.openMoney, Show: s.openShow, Click: s.openClick, Payment: s.payment}
}

func (b *Book) expire(now time.Time) {
	sec := now.Unix()
	today := truncateDay(now.In(b.DayLocation()))
	win := sec + int64(b.settings.WinTTL.Seconds())
	var backs []giveBack
	b.holds.Advance(sec, func(_ string, s *slot) (int64, bool) {
		if s.closed {
			return 0, false
		}
		if s.openMoney != 0 || s.openShow != 0 || s.openClick != 0 {
			backs = append(backs, giveBack{
				bit: s.bitID, day: s.day, place: s.place,
				money: s.openMoney, show: s.openShow, click: s.openClick,
			})
		}
		s.openMoney, s.openShow, s.openClick = 0, 0, 0
		s.closed = true
		s.until = win
		return win, true
	})
	for i := range backs {
		b.give(&backs[i], today)
	}
}

// Tick: релизы, полночь, возврат излишка, grant недостачи.
func (b *Book) Tick(ctx context.Context) {
	now := b.Now()
	b.expire(now)
	_ = b.rollDay(ctx, now)
	b.balance(ctx)
}

// rollDay сбрасывает дневной лимит кампании, если календарный день её пояса впереди budget_day.
// Пояс пустой — день Book. *_all и открытые удержания не трогает. Несколько пропущенных суток — один догон.
func (b *Book) rollDay(ctx context.Context, now time.Time) error {
	if b.lease == nil {
		return nil
	}
	b.mu.Lock()
	camps := make([]*camp, 0, len(b.camps))
	for _, c := range b.camps {
		camps = append(camps, c)
	}
	b.mu.Unlock()
	for _, c := range camps {
		if err := b.rollCamp(ctx, c, now); err != nil {
			return err
		}
	}
	b.mu.Lock()
	b.day = civilUTC(now.In(b.location("")))
	b.mu.Unlock()
	return nil
}

func (b *Book) rollCamp(ctx context.Context, c *camp, now time.Time) error {
	today := civilUTC(now.In(b.location(c.zone)))
	if !c.shardDay.IsZero() && !c.shardDay.Before(today) {
		return nil
	}
	row, err := b.lease.Get(ctx, c.id)
	if err != nil {
		return err
	}
	if row.Day.IsZero() {
		c.shardDay = today
		return nil
	}
	if domain.DayAction(row.Day, today) != domain.DayCatchUp {
		c.shardDay = today
		return nil
	}
	return b.catchUp(ctx, c, today, row)
}

func (b *Book) alignZone(ctx context.Context, c *camp, now time.Time) error {
	if b.lease == nil || c == nil {
		return nil
	}
	today := civilUTC(now.In(b.location(c.zone)))
	row, err := b.lease.Get(ctx, c.id)
	if err != nil {
		return err
	}
	if domain.DayAction(row.Day, today) == domain.DayCatchUp {
		return b.catchUp(ctx, c, today, row)
	}
	if !c.shardDay.IsZero() && civilUTC(row.Day).After(c.shardDay) {
		b.dumpDay(c)
		c.shardDay = civilUTC(row.Day)
	}
	return nil
}

func (b *Book) catchUp(ctx context.Context, c *camp, today time.Time, row Row) error {
	b.dumpDay(c)
	row.CampaignID = c.id
	row.Day = today
	row.MoneyDay = capMoney(c.caps.Set&domain.LimitMoneyDay != 0, c.caps.MoneyDay)
	row.ShowDay = capCount(c.caps.Set&domain.LimitShowDay != 0, c.caps.ShowDay)
	row.ClickDay = capCount(c.caps.Set&domain.LimitClickDay != 0, c.caps.ClickDay)
	if err := b.lease.SetLeft(ctx, row); err != nil {
		return err
	}
	c.shardDay = today
	return nil
}

func (b *Book) dumpDay(c *camp) {
	c.freeze()
	if c.moneyDay != nil {
		c.moneyDay.dump()
	}
	if c.showDay != nil {
		c.showDay.dump()
	}
	if c.clickDay != nil {
		c.clickDay.dump()
	}
	c.unfreeze()
}

func (b *Book) location(zone string) *time.Location {
	if zone == "" {
		if b.settings.DayLocation != nil {
			return b.settings.DayLocation
		}
		return time.UTC
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		if b.settings.DayLocation != nil {
			return b.settings.DayLocation
		}
		return time.UTC
	}
	return loc
}

func civilUTC(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func capMoney(on bool, dollars int64) *int64 {
	if !on {
		return nil
	}
	v := DollarsToMicros(dollars)
	return &v
}

func capCount(on bool, n int64) *int64 {
	if !on {
		return nil
	}
	return &n
}

func (b *Book) balance(ctx context.Context) {
	b.mu.Lock()
	camps := make([]*camp, 0, len(b.camps))
	for _, c := range b.camps {
		camps = append(camps, c)
	}
	b.mu.Unlock()
	var ret, grant []Ask
	type add struct {
		c *camp
		a Ask
	}
	var adds []add
	hungry := 0
	for _, c := range camps {
		c.freeze()
		aRet, aGrant := b.plan(c)
		if aRet != (Ask{CampaignID: c.id}) && nonempty(aRet) {
			b.takeFree(c, aRet)
			ret = append(ret, aRet)
		}
		if nonempty(aGrant) && hungry < maxGrantCamps {
			grant = append(grant, aGrant)
			adds = append(adds, add{c: c, a: aGrant})
			hungry++
		}
		c.tookMoney.Store(0)
		c.tookShow.Store(0)
		c.tookClick.Store(0)
		c.unfreeze()
	}
	if b.lease != nil && len(ret) > 0 {
		_ = b.lease.Return(ctx, ret)
	}
	var got []Ask
	if b.lease != nil && len(grant) > 0 {
		g, err := b.lease.Grant(ctx, grant)
		if err == nil {
			got = g
		}
	}
	by := map[uuid.UUID]Ask{}
	for _, a := range got {
		by[a.CampaignID] = a
	}
	for _, item := range adds {
		a := by[item.c.id]
		if !nonempty(a) {
			item.c.unfreeze()
			b.refreshStop(item.c)
			continue
		}
		item.c.freeze()
		b.addFree(item.c, a)
		item.c.unfreeze()
		b.refreshStop(item.c)
	}
	for _, c := range camps {
		b.refreshStop(c)
	}
}

func nonempty(a Ask) bool {
	return a.MoneyDay > 0 || a.MoneyAll > 0 || a.ShowDay > 0 || a.ShowAll > 0 || a.ClickDay > 0 || a.ClickAll > 0
}

func (b *Book) plan(c *camp) (Ask, Ask) {
	ret, grant := Ask{CampaignID: c.id}, Ask{CampaignID: c.id}
	planOne := func(m *meter, took int64, setRet, setGrant func(int64)) {
		if m == nil {
			return
		}
		unit := m.unit.Load()
		if unit < 1 {
			unit = 1
		}
		free := m.total()
		target := took
		if target < unit {
			target = unit
		}
		if free > 2*target && free-target >= unit {
			setRet(free - target)
			return
		}
		if free < target {
			setGrant(target - free)
		}
	}
	planOne(c.moneyDay, c.tookMoney.Load(), func(v int64) { ret.MoneyDay = v }, func(v int64) { grant.MoneyDay = v })
	planOne(c.moneyAll, c.tookMoney.Load(), func(v int64) { ret.MoneyAll = v }, func(v int64) { grant.MoneyAll = v })
	planOne(c.showDay, c.tookShow.Load(), func(v int64) { ret.ShowDay = v }, func(v int64) { grant.ShowDay = v })
	planOne(c.showAll, c.tookShow.Load(), func(v int64) { ret.ShowAll = v }, func(v int64) { grant.ShowAll = v })
	planOne(c.clickDay, c.tookClick.Load(), func(v int64) { ret.ClickDay = v }, func(v int64) { grant.ClickDay = v })
	planOne(c.clickAll, c.tookClick.Load(), func(v int64) { ret.ClickAll = v }, func(v int64) { grant.ClickAll = v })
	return ret, grant
}

func (b *Book) takeFree(c *camp, a Ask) {
	pull := func(m *meter, amt int64) {
		if m == nil || amt <= 0 {
			return
		}
		left := m.total() - amt
		if left < 0 {
			left = 0
		}
		m.spread(left)
	}
	pull(c.moneyDay, a.MoneyDay)
	pull(c.moneyAll, a.MoneyAll)
	pull(c.showDay, a.ShowDay)
	pull(c.showAll, a.ShowAll)
	pull(c.clickDay, a.ClickDay)
	pull(c.clickAll, a.ClickAll)
}

func (b *Book) addFree(c *camp, a Ask) {
	push := func(m *meter, amt int64) {
		if m == nil || amt <= 0 {
			return
		}
		m.spread(m.total() + amt)
	}
	push(c.moneyDay, a.MoneyDay)
	push(c.moneyAll, a.MoneyAll)
	push(c.showDay, a.ShowDay)
	push(c.showAll, a.ShowAll)
	push(c.clickDay, a.ClickDay)
	push(c.clickAll, a.ClickAll)
}

// SeedLeft кладёт невыданный остаток в тестах и сразу не раскладывает по шардам.
func (b *Book) SeedLeft(row Row) {
	if b.lease != nil {
		_ = b.lease.SetLeft(context.Background(), row)
	}
}

// PutFree раскладывает сумму по шардам — для тестов раскладки без тика.
func (b *Book) PutFree(c domain.Campaign, money, show, click int64) {
	b.Apply(c)
	x := b.campBit(c.BitID)
	if x == nil {
		return
	}
	x.freeze()
	if x.moneyDay != nil {
		x.moneyDay.spread(money)
	}
	if x.moneyAll != nil {
		x.moneyAll.spread(money)
	}
	if x.showDay != nil {
		x.showDay.spread(show)
	}
	if x.showAll != nil {
		x.showAll.spread(show)
	}
	if x.clickDay != nil {
		x.clickDay.spread(click)
	}
	if x.clickAll != nil {
		x.clickAll.spread(click)
	}
	x.unfreeze()
	b.refreshStop(x)
}

// SetMoneyAll ставит остаток money_all в тестах, не трогая money_day.
func (b *Book) SetMoneyAll(bitID uint32, v int64) {
	c := b.campBit(bitID)
	if c == nil || c.moneyAll == nil {
		return
	}
	c.freeze()
	c.moneyAll.spread(v)
	c.unfreeze()
	b.refreshStop(c)
}

// Shutdown возвращает свободные шарды и открытые удержания. Незакрытый Take не становится списанием.
func (b *Book) Shutdown(ctx context.Context) error {
	today := b.today()
	var backs []giveBack
	b.holds.Range(func(_ string, s *slot) {
		if s.closed {
			return
		}
		if s.openMoney == 0 && s.openShow == 0 && s.openClick == 0 {
			return
		}
		backs = append(backs, giveBack{
			bit: s.bitID, day: s.day, place: s.place,
			money: s.openMoney, show: s.openShow, click: s.openClick,
		})
		s.openMoney, s.openShow, s.openClick = 0, 0, 0
		s.closed = true
	})
	for i := range backs {
		b.give(&backs[i], today)
	}
	b.mu.Lock()
	camps := make([]*camp, 0, len(b.camps))
	for _, c := range b.camps {
		camps = append(camps, c)
	}
	b.mu.Unlock()
	var ret []Ask
	for _, c := range camps {
		c.freeze()
		a := Ask{CampaignID: c.id}
		if c.moneyDay != nil {
			a.MoneyDay = c.moneyDay.dump()
		}
		if c.moneyAll != nil {
			a.MoneyAll = c.moneyAll.dump()
		}
		if c.showDay != nil {
			a.ShowDay = c.showDay.dump()
		}
		if c.showAll != nil {
			a.ShowAll = c.showAll.dump()
		}
		if c.clickDay != nil {
			a.ClickDay = c.clickDay.dump()
		}
		if c.clickAll != nil {
			a.ClickAll = c.clickAll.dump()
		}
		c.unfreeze()
		if nonempty(a) {
			ret = append(ret, a)
		}
	}
	if b.lease != nil && len(ret) > 0 {
		return b.lease.Return(ctx, ret)
	}
	return nil
}

// Loop гоняет тик, пока ctx не отменён.
func (b *Book) Loop(ctx context.Context) {
	t := time.NewTicker(b.settings.Tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			b.SetTime(now)
			b.Tick(ctx)
		}
	}
}
