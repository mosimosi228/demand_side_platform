package wallet

import (
	"context"
	"fmt"
	"sync"
	"time"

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

	mu     sync.Mutex
	users  map[uuid.UUID]*acc
	holdMu sync.Mutex
	holds  map[string]hold
	hits   []hit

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
}

func (a *acc) available() int64 {
	return a.lease - a.reserved - a.unsettled
}

type hold struct {
	bid      string
	user     uuid.UUID
	campaign uuid.UUID
	payment  uint8
	micros   int64
}

type hit struct {
	at    time.Time
	user  uuid.UUID
	micro int64
}

// New собирает кошелёк. Open поднимает его на старте процесса.
func New(cfg config.Config, st store.Store, box *outbox.Log) *Wallet {
	return &Wallet{
		cfg:   cfg,
		store: st,
		box:   box,
		now:   time.Now,
		users: map[uuid.UUID]*acc{},
		holds: map[string]hold{},
		stop:  make(chan struct{}),
		wake:  make(chan struct{}, 1),
	}
}

// SetNow подменяет часы в тестах.
func (w *Wallet) SetNow(now func() time.Time) {
	if now != nil {
		w.now = now
	}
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
		w.account(row.UserID).lease += row.Micros
	}
	for _, rec := range w.box.Pending() {
		w.account(rec.User).unsettled += rec.Micros
	}
	return nil
}

// Loop крутит пополнение порции, heartbeat, возврат протухших порций и минутную пачку.
func (w *Wallet) Loop(ctx context.Context) {
	w.wg.Add(4)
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

func (w *Wallet) noteHit(user uuid.UUID, micros int64) {
	w.mu.Lock()
	w.hits = append(w.hits, hit{at: w.now(), user: user, micro: micros})
	w.mu.Unlock()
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
	w.holdMu.Lock()
	holds := w.holds
	w.holds = map[string]hold{}
	w.holdMu.Unlock()
	for _, h := range holds {
		acc := w.account(h.user)
		acc.mu.Lock()
		acc.reserved -= h.micros
		if acc.reserved < 0 {
			acc.reserved = 0
		}
		acc.mu.Unlock()
	}
}

func (w *Wallet) account(id uuid.UUID) *acc {
	w.mu.Lock()
	defer w.mu.Unlock()
	row := w.users[id]
	if row == nil {
		row = &acc{}
		w.users[id] = row
	}
	return row
}

func (w *Wallet) ids() []uuid.UUID {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]uuid.UUID, 0, len(w.users))
	for id := range w.users {
		out = append(out, id)
	}
	return out
}

// Reserve занимает цену в порции этой ноды. В базу и журнал не пишет.
func (w *Wallet) Reserve(user, campaign uuid.UUID, bid string, payment uint8, micros int64) bool {
	if micros <= 0 {
		return true
	}
	if user == uuid.Nil || bid == "" {
		return false
	}
	w.noteHit(user, micros)
	acc := w.account(user)
	acc.mu.Lock()
	defer acc.mu.Unlock()
	if micros > acc.maxBid {
		acc.maxBid = micros
	}
	w.holdMu.Lock()
	if _, ok := w.holds[bid]; ok {
		w.holdMu.Unlock()
		return true
	}
	if acc.available() < micros {
		w.holdMu.Unlock()
		w.kickRefill()
		return false
	}
	acc.reserved += micros
	w.holds[bid] = hold{bid: bid, user: user, campaign: campaign, payment: payment, micros: micros}
	w.holdMu.Unlock()
	return true
}

// Release снимает резерв. Повторный вызов ничего не меняет.
func (w *Wallet) Release(bid string) {
	if bid == "" {
		return
	}
	w.holdMu.Lock()
	h, ok := w.holds[bid]
	if !ok {
		w.holdMu.Unlock()
		return
	}
	delete(w.holds, bid)
	w.holdMu.Unlock()
	acc := w.account(h.user)
	acc.mu.Lock()
	acc.reserved -= h.micros
	if acc.reserved < 0 {
		acc.reserved = 0
	}
	acc.mu.Unlock()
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
	w.holdMu.Lock()
	h, held := w.holds[bid]
	if held {
		if !pays(h.payment, kind) {
			w.holdMu.Unlock()
			return nil
		}
		delete(w.holds, bid)
		user, campaign, micros = h.user, h.campaign, h.micros
	}
	w.holdMu.Unlock()
	if micros <= 0 || user == uuid.Nil {
		if held {
			w.putHold(h)
		}
		return nil
	}
	ok, err := w.box.Append(outbox.Record{
		Bid: bid, Kind: kind, User: user, Campaign: campaign, Micros: micros,
	})
	if err != nil {
		if held {
			w.putHold(h)
		}
		return err
	}
	if !ok {
		if held {
			acc := w.account(h.user)
			acc.mu.Lock()
			acc.reserved -= h.micros
			if acc.reserved < 0 {
				acc.reserved = 0
			}
			acc.mu.Unlock()
		}
		return nil
	}
	acc := w.account(user)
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

func (w *Wallet) putHold(h hold) {
	w.holdMu.Lock()
	w.holds[h.bid] = h
	w.holdMu.Unlock()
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
	hits := w.recent(now)
	for _, id := range w.ids() {
		acc := w.account(id)
		acc.mu.Lock()
		need := acc.target(hits, id) - acc.available()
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

func (a *acc) target(hits []hit, id uuid.UUID) int64 {
	target := a.maxBid
	var spent int64
	for _, item := range hits {
		if item.user == id {
			spent += item.micro
		}
	}
	if spent > target {
		target = spent
	}
	return target
}

func (w *Wallet) recent(now time.Time) []hit {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]hit, 0, len(w.hits))
	for _, item := range w.hits {
		if now.Sub(item.at) <= w.cfg.Horizon {
			out = append(out, item)
		}
	}
	w.hits = out
	return out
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
	hits := w.recent(now)
	for _, id := range w.ids() {
		acc := w.account(id)
		acc.mu.Lock()
		idle := acc.available()
		if keepCushion {
			idle -= acc.target(hits, id)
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
