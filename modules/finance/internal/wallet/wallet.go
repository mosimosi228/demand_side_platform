package wallet

import (
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"ad-network/demand/internal/expiry"
	"ad-network/demand/modules/finance/internal/config"
	"ad-network/demand/modules/finance/internal/outbox"
	"ad-network/demand/modules/finance/internal/store"
	"github.com/google/uuid"
)

const (
	PayShow   uint8 = 1
	PayClick  uint8 = 2
	KindShow        = "show"
	KindClick       = "click"
)

// Wallet — порция, резерв и журнал одной ноды.
type Wallet struct {
	cfg   config.Config
	store store.Store
	box   *outbox.Log
	now   func() time.Time

	lossTTL    int64
	winTTL     int64
	horizonSec int64
	slots      int

	users      sync.Map
	holds      *expiry.Wheel[[16]byte, hold]
	heldMicros atomic.Int64
	expireN    atomic.Int64

	stop     chan struct{}
	wake     chan struct{}
	refillMu sync.Mutex
	once     sync.Once
	wg       sync.WaitGroup
}

type acc struct {
	mu        sync.Mutex
	lease     int64
	reserved  int64
	unsettled int64
	maxBid    int64
	spent     []int64
	spentSec  []int64
}

func (a *acc) available() int64 {
	return a.lease - a.reserved - a.unsettled
}

// note пишет попытку ставки в секунду. Вызывать под a.mu.
func (a *acc) note(nowSec, micros int64, slots int) {
	if slots < 1 {
		slots = 1
	}
	if len(a.spent) != slots {
		a.spent = make([]int64, slots)
		a.spentSec = make([]int64, slots)
	}
	i := 0
	if nowSec > 0 {
		i = int(nowSec % int64(slots))
	}
	if a.spentSec[i] != nowSec {
		a.spentSec[i] = nowSec
		a.spent[i] = 0
	}
	a.spent[i] += micros
}

func (a *acc) target(nowSec, horizonSec int64) int64 {
	target := a.maxBid
	var spent int64
	for i := range a.spent {
		at := a.spentSec[i]
		if at == 0 || nowSec < at {
			continue
		}
		if nowSec-at <= horizonSec {
			spent += a.spent[i]
		}
	}
	if spent > target {
		target = spent
	}
	return target
}

type hold struct {
	acc      *acc
	user     uuid.UUID
	campaign uuid.UUID
	payment  uint8
	micros   int64
	until    int64
	won      bool
}

// New собирает кошелёк. loss и win — сроки резерва, те же, что у лимита кампании.
func New(cfg config.Config, st store.Store, box *outbox.Log, loss, win time.Duration) *Wallet {
	lossSec := secs(loss)
	winSec := secs(win)
	hSec, slots := horizonOf(cfg.Horizon)
	return &Wallet{
		cfg:        cfg,
		store:      st,
		box:        box,
		now:        time.Now,
		lossTTL:    lossSec,
		winTTL:     winSec,
		horizonSec: hSec,
		slots:      slots,
		holds:      expiry.New[[16]byte, hold](256, time.Duration(lossSec+winSec)*time.Second, holdHash, time.Now().Unix()),
		stop:       make(chan struct{}),
		wake:       make(chan struct{}, 1),
	}
}

func secs(d time.Duration) int64 {
	if d <= 0 {
		return 1
	}
	s := int64(d / time.Second)
	if d%time.Second != 0 {
		s++
	}
	if s < 1 {
		return 1
	}
	return s
}

func horizonOf(d time.Duration) (int64, int) {
	sec := int64(d / time.Second)
	if d%time.Second != 0 {
		sec++
	}
	if sec < 1 {
		sec = 1
	}
	return sec, int(sec) + 1
}

func holdHash(k [16]byte) uint64 {
	return binary.LittleEndian.Uint64(k[:8])
}

func keyOf(bid string) ([16]byte, bool) {
	id, err := uuid.Parse(bid)
	if err != nil {
		return [16]byte{}, false
	}
	return [16]byte(id), true
}

// SetNow подменяет часы в тестах и подтягивает часы колеса.
func (w *Wallet) SetNow(now func() time.Time) {
	if now == nil {
		return
	}
	w.now = now
	w.holds.Sync(now().Unix())
}

// Boot читает порции и журнал до приёма ставок.
func (w *Wallet) Boot(ctx context.Context) error {
	now := w.now()
	if err := w.store.Heartbeat(ctx, w.cfg.Node, now, w.cfg.LeaseTTL); err != nil {
		return err
	}
	leases, err := w.store.LoadLeases(ctx, w.cfg.Node, now)
	if err != nil {
		return err
	}
	for _, row := range leases {
		acc := w.account(row.UserID)
		acc.mu.Lock()
		acc.lease += row.Micros
		acc.mu.Unlock()
	}
	for _, rec := range w.box.Pending() {
		acc := w.account(rec.User)
		acc.mu.Lock()
		acc.unsettled += rec.Micros
		acc.mu.Unlock()
	}
	return nil
}

// Loop крутит пополнение порции, heartbeat, возврат протухших порций, минутную пачку и срок резерва.
func (w *Wallet) Loop(ctx context.Context) {
	w.wg.Add(5)
	go w.every(ctx, w.cfg.Refill, func() {
		_ = w.Refill(ctx)
		_ = w.Heartbeat(ctx)
		_ = w.Sweep(ctx)
	})
	go w.wakeRefill(ctx)
	go w.every(ctx, w.cfg.Flush, func() {
		_ = w.Flush(ctx)
		_ = w.ReturnIdle(ctx)
	})
	go w.every(ctx, w.cfg.OutboxSync, func() {
		_ = w.box.Sync()
	})
	go w.every(ctx, time.Second, func() {
		w.expire(w.now())
	})
}

func (w *Wallet) wakeRefill(ctx context.Context) {
	defer w.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stop:
			return
		case <-w.wake:
			_ = w.Refill(ctx)
		}
	}
}

func (w *Wallet) kickRefill() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Wallet) every(ctx context.Context, every time.Duration, fn func()) {
	defer w.wg.Done()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.stop:
			return
		case <-t.C:
			fn()
		}
	}
}

// Shutdown возвращает открытые резервы, проводит журнал и сдачу.
func (w *Wallet) Shutdown(ctx context.Context) error {
	w.once.Do(func() { close(w.stop) })
	w.wg.Wait()
	w.releaseAll()
	if err := w.Flush(ctx); err != nil {
		return err
	}
	if err := w.returnIdle(ctx, false); err != nil {
		return err
	}
	return w.box.Sync()
}

func (w *Wallet) releaseAll() {
	sums := map[*acc]int64{}
	var freed int64
	w.holds.Drain(func(_ [16]byte, h hold) {
		sums[h.acc] += h.micros
		freed += h.micros
	})
	for a, m := range sums {
		w.unreserve(a, m)
	}
	if freed != 0 {
		w.heldMicros.Add(-freed)
	}
}

func (w *Wallet) account(id uuid.UUID) *acc {
	if v, ok := w.users.Load(id); ok {
		return v.(*acc)
	}
	row := &acc{}
	actual, _ := w.users.LoadOrStore(id, row)
	return actual.(*acc)
}

func (w *Wallet) ids() []uuid.UUID {
	out := make([]uuid.UUID, 0)
	w.users.Range(func(key, _ any) bool {
		out = append(out, key.(uuid.UUID))
		return true
	})
	return out
}

func (w *Wallet) put(k [16]byte, h hold, until int64) bool {
	h.until = until
	if !w.holds.Put(k, h, until) {
		return false
	}
	w.heldMicros.Add(h.micros)
	return true
}

func (w *Wallet) drop(k [16]byte) (hold, bool) {
	h, ok := w.holds.Delete(k)
	if !ok {
		return hold{}, false
	}
	w.heldMicros.Add(-h.micros)
	return h, true
}

func (w *Wallet) unreserve(a *acc, micros int64) {
	if a == nil || micros == 0 {
		return
	}
	a.mu.Lock()
	a.reserved -= micros
	if a.reserved < 0 {
		a.reserved = 0
	}
	a.mu.Unlock()
}

// Reserve занимает цену в порции этой ноды. В базу и журнал не пишет.
// ID ставки — uuid. Повтор того же id ничего не добавляет.
func (w *Wallet) Reserve(user, campaign uuid.UUID, bid string, payment uint8, micros int64) bool {
	if micros <= 0 {
		return true
	}
	if user == uuid.Nil || bid == "" {
		return false
	}
	k, ok := keyOf(bid)
	if !ok {
		return false
	}
	if _, exists := w.holds.Get(k); exists {
		return true
	}
	acc := w.account(user)
	acc.mu.Lock()
	if micros > acc.maxBid {
		acc.maxBid = micros
	}
	acc.note(w.now().Unix(), micros, w.slots)
	if acc.available() < micros {
		acc.mu.Unlock()
		w.kickRefill()
		return false
	}
	acc.reserved += micros
	acc.mu.Unlock()

	h := hold{
		acc: acc, user: user, campaign: campaign, payment: payment, micros: micros,
		until: w.now().Unix() + w.lossTTL,
	}
	if !w.put(k, h, h.until) {
		w.unreserve(acc, micros)
		return true
	}
	return true
}

// Win переносит срок на win_ttl. Повторный вызов и nurl после просрочки ничего не делают.
func (w *Wallet) Win(bid string) {
	k, ok := keyOf(bid)
	if !ok {
		return
	}
	until := w.now().Unix() + w.winTTL
	w.holds.Update(k, func(h *hold, cur int64) (int64, bool) {
		if h.won {
			h.until = cur
			return cur, true
		}
		h.won = true
		h.until = until
		return until, true
	})
}

// Release снимает резерв. Повторный вызов ничего не меняет.
func (w *Wallet) Release(bid string) {
	k, ok := keyOf(bid)
	if !ok {
		return
	}
	h, ok := w.drop(k)
	if !ok {
		return
	}
	w.unreserve(h.acc, h.micros)
}

// CommitShow пишет журнал, если кампания платит за показ.
func (w *Wallet) CommitShow(bid string, user, campaign uuid.UUID, payment uint8, micros int64) error {
	return w.commit(KindShow, bid, user, campaign, payment, micros)
}

// CommitClick пишет журнал, если кампания платит за клик.
func (w *Wallet) CommitClick(bid string, user, campaign uuid.UUID, payment uint8, micros int64) error {
	return w.commit(KindClick, bid, user, campaign, payment, micros)
}

func (w *Wallet) commit(kind, bid string, user, campaign uuid.UUID, payment uint8, micros int64) error {
	if bid == "" || !pays(payment, kind) {
		return nil
	}
	k, ok := keyOf(bid)
	if !ok {
		return nil
	}
	var saved hold
	matched := false
	found := w.holds.Update(k, func(h *hold, until int64) (int64, bool) {
		h.until = until
		saved = *h
		matched = pays(h.payment, kind)
		return until, true
	})
	held := false
	if found {
		if !matched {
			return nil
		}
		if _, ok := w.drop(k); ok {
			held = true
			user, campaign, micros = saved.user, saved.campaign, saved.micros
		}
	}
	if micros <= 0 || user == uuid.Nil {
		if held {
			w.put(k, saved, saved.until)
		}
		return nil
	}
	wrote, err := w.box.Append(outbox.Record{
		Bid: bid, Kind: kind, User: user, Campaign: campaign, Micros: micros,
	})
	if err != nil {
		if held {
			w.put(k, saved, saved.until)
		}
		return err
	}
	if !wrote {
		if held {
			w.unreserve(saved.acc, saved.micros)
		}
		return nil
	}
	acc := w.account(user)
	if held && saved.acc != nil {
		acc = saved.acc
	}
	acc.mu.Lock()
	if held {
		acc.reserved -= micros
		if acc.reserved < 0 {
			acc.reserved = 0
		}
	}
	acc.unsettled += micros
	acc.mu.Unlock()
	return nil
}

func pays(payment uint8, kind string) bool {
	switch kind {
	case KindShow:
		return payment == PayShow
	case KindClick:
		return payment == PayClick
	default:
		return false
	}
}

// Expire снимает резервы, срок которых наступил. В базу не пишет.
func (w *Wallet) Expire(now time.Time) {
	w.expire(now)
}

func (w *Wallet) expire(now time.Time) {
	sums := map[*acc]int64{}
	var freed int64
	w.holds.Advance(now.Unix(), func(_ [16]byte, h *hold) (int64, bool) {
		sums[h.acc] += h.micros
		freed += h.micros
		return 0, false
	})
	for a, m := range sums {
		w.unreserve(a, m)
	}
	if freed != 0 {
		w.heldMicros.Add(-freed)
	}
	if w.expireN.Add(1)%60 == 0 {
		slog.Info("finance holds", "count", w.holds.Len(), "micros", w.heldMicros.Load())
	}
}

// Credit пополняет свободный остаток. Повтор ключа вторую проводку не делает.
func (w *Wallet) Credit(ctx context.Context, user uuid.UUID, micros int64, key, comment string) (store.Balance, bool, error) {
	return w.store.Credit(ctx, user, micros, key, comment, w.now())
}

// Debit списывает только свободный остаток.
func (w *Wallet) Debit(ctx context.Context, user uuid.UUID, micros int64, key, comment string) (store.Balance, bool, error) {
	return w.store.Debit(ctx, user, micros, key, comment, w.now())
}

// View читает свободный остаток и живые порции.
func (w *Wallet) View(ctx context.Context, user uuid.UUID) (store.Balance, error) {
	return w.store.View(ctx, user, w.now())
}

// History — страница проводок, сначала новые.
func (w *Wallet) History(ctx context.Context, user uuid.UUID, limit, offset int32) ([]store.Tx, int64, error) {
	return w.store.History(ctx, user, limit, offset)
}

// Refill добирает порцию, если локально доступного меньше запаса на ставки за horizon.
// Ставка этот метод не ждёт и в базу не ходит.
func (w *Wallet) Refill(ctx context.Context) error {
	w.refillMu.Lock()
	defer w.refillMu.Unlock()
	now := w.now()
	sec := now.Unix()
	for _, id := range w.ids() {
		acc := w.account(id)
		acc.mu.Lock()
		need := acc.target(sec, w.horizonSec) - acc.available()
		if need < 0 {
			need = 0
		}
		acc.mu.Unlock()
		if need == 0 {
			continue
		}
		taken, err := w.store.TakeLease(ctx, w.cfg.Node, id, need, now, w.cfg.LeaseTTL)
		if err != nil {
			return err
		}
		if taken == 0 {
			continue
		}
		acc.mu.Lock()
		acc.lease += taken
		acc.mu.Unlock()
	}
	return nil
}

// Ensure сразу забирает порцию, если локально не хватает на одну ставку.
// Горячий путь это не вызывает: там порцию добирает фоновый тик.
func (w *Wallet) Ensure(ctx context.Context, user uuid.UUID, micros int64) error {
	if user == uuid.Nil || micros <= 0 {
		return nil
	}
	acc := w.account(user)
	acc.mu.Lock()
	if micros > acc.maxBid {
		acc.maxBid = micros
	}
	need := micros - acc.available()
	if need < 0 {
		need = 0
	}
	acc.mu.Unlock()
	if need == 0 {
		return nil
	}
	taken, err := w.store.TakeLease(ctx, w.cfg.Node, user, need, w.now(), w.cfg.LeaseTTL)
	if err != nil {
		return err
	}
	if taken == 0 {
		return nil
	}
	acc.mu.Lock()
	acc.lease += taken
	acc.mu.Unlock()
	return nil
}

// Heartbeat продлевает свои порции.
func (w *Wallet) Heartbeat(ctx context.Context) error {
	return w.store.Heartbeat(ctx, w.cfg.Node, w.now(), w.cfg.LeaseTTL)
}

// Sweep возвращает на счёт порции, у которых кончился срок.
func (w *Wallet) Sweep(ctx context.Context) error {
	return w.store.Sweep(ctx, w.now())
}

// ReturnIdle отдаёт на счёт простаивающую часть порции сверх запаса на ставки.
func (w *Wallet) ReturnIdle(ctx context.Context) error {
	return w.returnIdle(ctx, true)
}

func (w *Wallet) returnIdle(ctx context.Context, keepCushion bool) error {
	now := w.now()
	sec := now.Unix()
	for _, id := range w.ids() {
		acc := w.account(id)
		acc.mu.Lock()
		idle := acc.available()
		if keepCushion {
			idle -= acc.target(sec, w.horizonSec)
		}
		if idle < 0 {
			idle = 0
		}
		if idle == 0 {
			acc.mu.Unlock()
			continue
		}
		err := w.store.ReturnLease(ctx, w.cfg.Node, id, idle)
		if err != nil {
			acc.mu.Unlock()
			return err
		}
		acc.lease -= idle
		acc.mu.Unlock()
	}
	return nil
}

// Flush проводит журнал: одна проводка на пользователя и окно, внутри суммы кампаний.
func (w *Wallet) Flush(ctx context.Context) error {
	now := w.now()
	window := now.UTC().Truncate(w.cfg.Flush)
	grouped := map[uuid.UUID][]outbox.Record{}
	for _, rec := range w.box.Pending() {
		grouped[rec.User] = append(grouped[rec.User], rec)
	}
	for user, rows := range grouped {
		if err := w.flushUser(ctx, user, window, rows, now); err != nil {
			return err
		}
	}
	return nil
}

func (w *Wallet) flushUser(ctx context.Context, user uuid.UUID, window time.Time, rows []outbox.Record, now time.Time) error {
	acc := w.account(user)
	acc.mu.Lock()
	defer acc.mu.Unlock()
	sum := int64(0)
	for _, rec := range rows {
		sum += rec.Micros
	}
	cover := acc.lease - acc.reserved
	if cover < 0 {
		cover = 0
	}
	if sum > cover {
		need := sum - cover
		taken, err := w.store.TakeLease(ctx, w.cfg.Node, user, need, now, w.cfg.LeaseTTL)
		if err != nil {
			return err
		}
		acc.lease += taken
		cover = acc.lease - acc.reserved
		if cover < 0 {
			cover = 0
		}
	}
	post, chosen := prefix(rows, cover)
	if post <= 0 {
		acc.unsettled = sum
		return nil
	}
	lines := linesOf(chosen)
	key := fmt.Sprintf("%s|%s|%s", w.cfg.Node, user.String(), window.Format(time.RFC3339Nano))
	applied, stored, err := w.store.Spend(ctx, w.cfg.Node, user, window, post, lines, key, now)
	if err != nil {
		return err
	}
	ackSum := post
	ackRows := chosen
	if applied {
		acc.lease -= post
		if acc.lease < 0 {
			acc.lease = 0
		}
	} else {
		ackSum, ackRows = prefix(rows, stored)
		if ackSum != stored {
			ackRows = nil
			ackSum = 0
		}
	}
	if len(ackRows) > 0 {
		acked := map[uint64]struct{}{}
		for _, rec := range ackRows {
			acked[rec.Seq] = struct{}{}
		}
		if err := w.box.Ack(acked); err != nil {
			return err
		}
	}
	left := sum - ackSum
	if left < 0 {
		left = 0
	}
	acc.unsettled = left
	return nil
}

func prefix(rows []outbox.Record, cover int64) (int64, []outbox.Record) {
	var sum int64
	out := make([]outbox.Record, 0, len(rows))
	for _, rec := range rows {
		if rec.Micros <= 0 {
			continue
		}
		if sum+rec.Micros > cover {
			break
		}
		sum += rec.Micros
		out = append(out, rec)
	}
	return sum, out
}

func linesOf(rows []outbox.Record) []store.Line {
	by := map[uuid.UUID]int64{}
	order := make([]uuid.UUID, 0)
	for _, rec := range rows {
		if _, ok := by[rec.Campaign]; !ok {
			order = append(order, rec.Campaign)
		}
		by[rec.Campaign] += rec.Micros
	}
	out := make([]store.Line, 0, len(order))
	for _, id := range order {
		out = append(out, store.Line{Campaign: id, Micros: by[id]})
	}
	return out
}
