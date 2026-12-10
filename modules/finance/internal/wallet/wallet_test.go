package wallet

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ad-network/demand/modules/finance/internal/config"
	"ad-network/demand/modules/finance/internal/outbox"
	"ad-network/demand/modules/finance/internal/store"
	"github.com/google/uuid"
)

func newWallet(t *testing.T, node string) (*Wallet, *store.Memory) {
	t.Helper()
	box, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = box.Close() })
	st := store.NewMemory()
	w := New(config.Defaults(node), st, box)
	w.SetNow(func() time.Time { return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC) })
	return w, st
}

func credit(t *testing.T, w *Wallet, user uuid.UUID, micros int64) {
	t.Helper()
	if _, applied, err := w.Credit(context.Background(), user, micros, "credit-"+user.String(), "seed"); err != nil || !applied {
		t.Fatalf("credit %v %v", applied, err)
	}
}

func fill(t *testing.T, w *Wallet, user, camp uuid.UUID, price int64) {
	t.Helper()
	warm := "warm-" + user.String()
	if w.Reserve(user, camp, warm, PayShow, price) {
		w.Release(warm)
		return
	}
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !w.Reserve(user, camp, warm, PayShow, price) {
		t.Fatal("lease")
	}
	w.Release(warm)
}

func TestReserveReleaseAndParallel(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 50)
	fill(t, w, user, camp, 50)
	if !w.Reserve(user, camp, "once", PayShow, 10) {
		t.Fatal("reserve")
	}
	w.Release("once")
	w.Release("once")
	var okCount atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if w.Reserve(user, camp, uuid.NewString(), PayShow, 1) {
				okCount.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if okCount.Load() != 50 {
		t.Fatalf("reserves %d", okCount.Load())
	}
}

func TestReserveNeedsMoney(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	if w.Reserve(user, uuid.New(), "b", PayShow, 10) {
		t.Fatal("empty purse")
	}
	if !w.Reserve(user, uuid.New(), "z", PayShow, 0) {
		t.Fatal("zero price")
	}
}

func TestTwoNodesDoNotShareFree(t *testing.T) {
	boxA, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	boxB, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = boxA.Close(); _ = boxB.Close() })
	st := store.NewMemory()
	a := New(config.Defaults("a"), st, boxA)
	b := New(config.Defaults("b"), st, boxB)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	a.SetNow(func() time.Time { return now })
	b.SetNow(func() time.Time { return now })
	user := uuid.New()
	camp := uuid.New()
	credit(t, a, user, 1000)
	_ = a.Reserve(user, camp, "wa", PayShow, 1000)
	_ = b.Reserve(user, camp, "wb", PayShow, 1000)
	if err = a.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = b.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := a.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Free+view.Leased != 1000 || view.Free < 0 || view.Leased > 1000 {
		t.Fatalf("%+v", view)
	}
	if view.Leased != 1000 || view.Free != 0 {
		t.Fatalf("one node should hold the free balance %+v", view)
	}
}

func TestRefillAtLeastOneBid(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	if w.Reserve(user, camp, "b", PayShow, 3000) {
		t.Fatal("before refill")
	}
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased < 3000 {
		t.Fatalf("leased %d", view.Leased)
	}
	if !w.Reserve(user, camp, "b", PayShow, 3000) {
		t.Fatal("after refill")
	}
}

func TestRefillCoversBidBurst(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 100_000)
	const price = int64(1000)
	const n = 20
	for i := 0; i < n; i++ {
		if w.Reserve(user, camp, uuid.NewString(), PayShow, price) {
			t.Fatal("lease is empty")
		}
	}
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	ok := 0
	for i := 0; i < n; i++ {
		if w.Reserve(user, camp, uuid.NewString(), PayShow, price) {
			ok++
		}
	}
	if ok != n {
		t.Fatalf("got %d of %d", ok, n)
	}
}

func TestEmptyAccountGivesNoLease(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	_ = w.Reserve(user, uuid.New(), "b", PayShow, 100)
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != 0 || view.Free != 0 {
		t.Fatalf("%+v", view)
	}
}

func TestChargeRulesAndLate(t *testing.T) {
	w, st := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 20_000)
	fill(t, w, user, camp, 3000)
	if !w.Reserve(user, camp, "show", PayShow, 3000) {
		t.Fatal("reserve show")
	}
	if err := w.CommitClick("show", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 0 {
		t.Fatal("click charged a show campaign")
	}
	if err := w.CommitShow("show", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("show", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 1 {
		t.Fatalf("dup %d", len(w.box.Pending()))
	}
	if err := w.CommitShow("zero", user, camp, PayShow, 0); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 1 {
		t.Fatal("zero price")
	}
	lateCamp := uuid.New()
	if err := w.CommitClick("late", user, lateCamp, PayClick, 1500); err != nil {
		t.Fatal(err)
	}
	rows := w.box.Pending()
	if len(rows) != 2 || rows[1].Campaign != lateCamp || rows[1].User != user || rows[1].Micros != 1500 {
		t.Fatalf("%+v", rows)
	}
	_ = st
}

func TestFlushSplitsCampaignsAndIsIdempotent(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	a := uuid.New()
	b := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, a, 4000)
	if !w.Reserve(user, a, "a", PayShow, 1000) {
		t.Fatal("a")
	}
	if err := w.CommitShow("a", user, a, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("b", user, b, PayShow, 2500); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, total, err := w.History(context.Background(), user, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	spends := 0
	var spend store.Tx
	for _, row := range rows {
		if row.Kind == store.KindSpend {
			spends++
			spend = row
		}
	}
	if spends != 1 || total < 2 || spend.Micros != 3500 || len(spend.Campaigns) != 2 {
		t.Fatalf("spends %d total %d tx %+v", spends, total, spend)
	}
	if len(w.box.Pending()) != 0 {
		t.Fatal("pending left")
	}
	if err = w.ReturnIdle(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Free+view.Leased != 10_000-3500 || view.Free < 0 {
		t.Fatalf("%+v", view)
	}
}

func TestFlushKeepsTail(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 1600)
	fill(t, w, user, camp, 1600)
	if err := w.CommitShow("a", user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("b", user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 1 {
		t.Fatalf("tail %d", len(w.box.Pending()))
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Free < 0 || view.Free+view.Leased != 600 {
		t.Fatalf("%+v", view)
	}
}

func TestTwoNodesFlushOwnWindows(t *testing.T) {
	boxA, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	boxB, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = boxA.Close(); _ = boxB.Close() })
	st := store.NewMemory()
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	a := New(config.Defaults("a"), st, boxA)
	b := New(config.Defaults("b"), st, boxB)
	a.SetNow(func() time.Time { return now })
	b.SetNow(func() time.Time { return now })
	user := uuid.New()
	camp := uuid.New()
	credit(t, a, user, 5000)
	fill(t, a, user, camp, 2000)
	fill(t, b, user, camp, 2000)
	if err = a.CommitShow("a1", user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err = b.CommitClick("b1", user, camp, PayClick, 800); err != nil {
		t.Fatal(err)
	}
	if err = a.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = b.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, _, err := a.History(context.Background(), user, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	spends := 0
	var sum int64
	for _, row := range rows {
		if row.Kind == store.KindSpend {
			spends++
			sum += row.Micros
		}
	}
	if spends != 2 || sum != 1800 {
		t.Fatalf("spends %d sum %d", spends, sum)
	}
}

func TestLeaseTTL(t *testing.T) {
	w, _ := newWallet(t, "live")
	user := uuid.New()
	camp := uuid.New()
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	w.SetNow(func() time.Time { return start })
	credit(t, w, user, 4000)
	fill(t, w, user, camp, 4000)
	if err := w.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != 4000 {
		t.Fatalf("live lease swept %+v", view)
	}
	w.SetNow(func() time.Time { return start.Add(90 * time.Second) })
	if err = w.Heartbeat(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = w.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err = w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != 4000 {
		t.Fatalf("heartbeat lost the lease %+v", view)
	}
	w.SetNow(func() time.Time { return start.Add(90*time.Second + 3*time.Minute) })
	if err = w.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = w.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err = w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != 0 || view.Free != 4000 {
		t.Fatalf("after ttl %+v", view)
	}
}

func TestReplayAfterTTL(t *testing.T) {
	dir := t.TempDir()
	box, err := outbox.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	st := store.NewMemory()
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	w := New(config.Defaults("dead"), st, box)
	w.SetNow(func() time.Time { return start })
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 5000)
	fill(t, w, user, camp, 5000)
	if err = w.CommitShow("late-a", user, camp, PayShow, 400); err != nil {
		t.Fatal(err)
	}
	if err = w.CommitShow("late-b", user, camp, PayShow, 3600); err != nil {
		t.Fatal(err)
	}
	w.SetNow(func() time.Time { return start.Add(3 * time.Minute) })
	if err = w.Sweep(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err = box.Close(); err != nil {
		t.Fatal(err)
	}
	box2, err := outbox.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = box2.Close() })
	w2 := New(config.Defaults("dead"), st, box2)
	w2.SetNow(func() time.Time { return start.Add(4 * time.Minute) })
	if err = w2.Boot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = st.TakeLease(context.Background(), "other", user, 4500, w2.now(), time.Minute); err != nil {
		t.Fatal(err)
	}
	if err = w2.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(w2.box.Pending()) != 1 {
		t.Fatalf("tail %d", len(w2.box.Pending()))
	}
	view, err := w2.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Free != 0 {
		t.Fatalf("free %d", view.Free)
	}
	rows, _, err := w2.History(context.Background(), user, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	var spent int64
	for _, row := range rows {
		if row.Kind == store.KindSpend {
			spent += row.Micros
		}
	}
	if spent != 400 {
		t.Fatalf("spent %d", spent)
	}
}

func TestShutdownDropsOpenReserveAndPostsShow(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 5000)
	if !w.Reserve(user, camp, "open", PayShow, 2000) {
		t.Fatal("open")
	}
	if !w.Reserve(user, camp, "done", PayShow, 1500) {
		t.Fatal("done")
	}
	if err := w.CommitShow("done", user, camp, PayShow, 1500); err != nil {
		t.Fatal(err)
	}
	if err := w.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	rows, _, err := w.History(context.Background(), user, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	var spent int64
	for _, row := range rows {
		if row.Kind == store.KindSpend {
			spent += row.Micros
		}
	}
	if spent != 1500 {
		t.Fatalf("spent %d", spent)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Total() != 10_000-1500 || view.Leased != 0 {
		t.Fatalf("%+v", view)
	}
}

func TestDebitCannotPassFree(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 5000)
	fill(t, w, user, camp, 4000)
	if _, _, err := w.Debit(context.Background(), user, 2000, "d1", ""); err != store.ErrInsufficient {
		t.Fatalf("%v", err)
	}
	view, applied, err := w.Debit(context.Background(), user, 1000, "d2", "adj")
	if err != nil || !applied || view.Free != 0 {
		t.Fatalf("%+v %v %v", view, applied, err)
	}
	view, applied, err = w.Debit(context.Background(), user, 1000, "d2", "adj")
	if err != nil || applied || view.Free != 0 {
		t.Fatalf("repeat %+v %v %v", view, applied, err)
	}
}

func TestCreditRepeat(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	if _, applied, err := w.Credit(context.Background(), user, 100, "k", ""); err != nil || !applied {
		t.Fatal(err)
	}
	view, applied, err := w.Credit(context.Background(), user, 100, "k", "")
	if err != nil || applied || view.Free != 100 {
		t.Fatalf("%+v %v %v", view, applied, err)
	}
}

func TestEnsurePullsPurseBeforeBid(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	if w.Reserve(user, camp, "b", PayShow, 3000) {
		t.Fatal("purse is empty before ensure")
	}
	if err := w.Ensure(context.Background(), user, 3000); err != nil {
		t.Fatal(err)
	}
	if !w.Reserve(user, camp, "b", PayShow, 3000) {
		t.Fatal("ensure did not cover the bid")
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Free != 7_000 || view.Leased != 3_000 {
		t.Fatalf("%+v", view)
	}
}
