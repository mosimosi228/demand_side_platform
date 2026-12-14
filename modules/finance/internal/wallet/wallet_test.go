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
	w := New(config.Defaults(node), st, box, 5*time.Second, 30*time.Minute)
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
	warm := uuid.NewString()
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
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-000000000001", PayShow, 10) {
		t.Fatal("reserve")
	}
	w.Release("00000000-0000-4000-8000-000000000001")
	w.Release("00000000-0000-4000-8000-000000000001")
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
	if w.Reserve(user, uuid.New(), "00000000-0000-4000-8000-00000000000b", PayShow, 10) {
		t.Fatal("empty purse")
	}
	if !w.Reserve(user, uuid.New(), "00000000-0000-4000-8000-00000000000c", PayShow, 0) {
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
	a := New(config.Defaults("a"), st, boxA, 5*time.Second, 30*time.Minute)
	b := New(config.Defaults("b"), st, boxB, 5*time.Second, 30*time.Minute)
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	a.SetNow(func() time.Time { return now })
	b.SetNow(func() time.Time { return now })
	user := uuid.New()
	camp := uuid.New()
	credit(t, a, user, 1000)
	_ = a.Reserve(user, camp, "00000000-0000-4000-8000-0000000000a1", PayShow, 1000)
	_ = b.Reserve(user, camp, "00000000-0000-4000-8000-0000000000b1", PayShow, 1000)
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
	if w.Reserve(user, camp, "00000000-0000-4000-8000-00000000000b", PayShow, 3000) {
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
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-00000000000b", PayShow, 3000) {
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
	_ = w.Reserve(user, uuid.New(), "00000000-0000-4000-8000-00000000000b", PayShow, 100)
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
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-000000000010", PayShow, 3000) {
		t.Fatal("reserve show")
	}
	if err := w.CommitClick("00000000-0000-4000-8000-000000000010", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 0 {
		t.Fatal("click charged a show campaign")
	}
	if err := w.CommitShow("00000000-0000-4000-8000-000000000010", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("00000000-0000-4000-8000-000000000010", user, camp, PayShow, 3000); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 1 {
		t.Fatalf("dup %d", len(w.box.Pending()))
	}
	if err := w.CommitShow("00000000-0000-4000-8000-000000000011", user, camp, PayShow, 0); err != nil {
		t.Fatal(err)
	}
	if len(w.box.Pending()) != 1 {
		t.Fatal("zero price")
	}
	lateCamp := uuid.New()
	if err := w.CommitClick("00000000-0000-4000-8000-000000000012", user, lateCamp, PayClick, 1500); err != nil {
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
	if !w.Reserve(user, a, "00000000-0000-4000-8000-00000000000a", PayShow, 1000) {
		t.Fatal("a")
	}
	if err := w.CommitShow("00000000-0000-4000-8000-00000000000a", user, a, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("00000000-0000-4000-8000-00000000000b", user, b, PayShow, 2500); err != nil {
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
	if err := w.CommitShow("00000000-0000-4000-8000-00000000000a", user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err := w.CommitShow("00000000-0000-4000-8000-00000000000b", user, camp, PayShow, 1000); err != nil {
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
	a := New(config.Defaults("a"), st, boxA, 5*time.Second, 30*time.Minute)
	b := New(config.Defaults("b"), st, boxB, 5*time.Second, 30*time.Minute)
	a.SetNow(func() time.Time { return now })
	b.SetNow(func() time.Time { return now })
	user := uuid.New()
	camp := uuid.New()
	credit(t, a, user, 5000)
	fill(t, a, user, camp, 2000)
	fill(t, b, user, camp, 2000)
	if err = a.CommitShow("00000000-0000-4000-8000-0000000000a2", user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if err = b.CommitClick("00000000-0000-4000-8000-0000000000b2", user, camp, PayClick, 800); err != nil {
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
	w := New(config.Defaults("dead"), st, box, 5*time.Second, 30*time.Minute)
	w.SetNow(func() time.Time { return start })
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 5000)
	fill(t, w, user, camp, 5000)
	if err = w.CommitShow("00000000-0000-4000-8000-000000000021", user, camp, PayShow, 400); err != nil {
		t.Fatal(err)
	}
	if err = w.CommitShow("00000000-0000-4000-8000-000000000022", user, camp, PayShow, 3600); err != nil {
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
	w2 := New(config.Defaults("dead"), st, box2, 5*time.Second, 30*time.Minute)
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
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-000000000031", PayShow, 2000) {
		t.Fatal("00000000-0000-4000-8000-000000000031")
	}
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-000000000032", PayShow, 1500) {
		t.Fatal("00000000-0000-4000-8000-000000000032")
	}
	if err := w.CommitShow("00000000-0000-4000-8000-000000000032", user, camp, PayShow, 1500); err != nil {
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

func BenchmarkReserveParallel(b *testing.B) {
	bench := func(b *testing.B, users int) {
		box, err := outbox.Open(b.TempDir())
		if err != nil {
			b.Fatal(err)
		}
		b.Cleanup(func() { _ = box.Close() })
		st := store.NewMemory()
		w := New(config.Defaults("bench"), st, box, 5*time.Second, 30*time.Minute)
		ids := make([]uuid.UUID, users)
		camp := uuid.New()
		ctx := context.Background()
		for i := range ids {
			ids[i] = uuid.New()
			if _, applied, err := w.Credit(ctx, ids[i], 1<<62, "c-"+ids[i].String(), "seed"); err != nil || !applied {
				b.Fatal(err)
			}
			if err := w.Ensure(ctx, ids[i], 1<<40); err != nil {
				b.Fatal(err)
			}
		}
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				id := uuid.NewString()
				if w.Reserve(ids[i%users], camp, id, PayShow, 1) {
					w.Release(id)
				}
				i++
			}
		})
	}
	b.Run("users1", func(b *testing.B) { bench(b, 1) })
	b.Run("users10000", func(b *testing.B) { bench(b, 10000) })
}

func TestEnsurePullsPurseBeforeBid(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	if w.Reserve(user, camp, "00000000-0000-4000-8000-00000000000b", PayShow, 3000) {
		t.Fatal("purse is empty before ensure")
	}
	if err := w.Ensure(context.Background(), user, 3000); err != nil {
		t.Fatal(err)
	}
	if !w.Reserve(user, camp, "00000000-0000-4000-8000-00000000000b", PayShow, 3000) {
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

func reservedOf(w *Wallet, user uuid.UUID) int64 {
	acc := w.account(user)
	acc.mu.Lock()
	defer acc.mu.Unlock()
	return acc.reserved
}

func unsettledOf(w *Wallet, user uuid.UUID) int64 {
	acc := w.account(user)
	acc.mu.Lock()
	defer acc.mu.Unlock()
	return acc.unsettled
}

func TestRejectsBidThatIsNotUUID(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 1000)
	if w.Reserve(user, camp, "not-a-uuid", PayShow, 1000) {
		t.Fatal("bad id")
	}
	if !w.Reserve(user, camp, uuid.NewString(), PayShow, 1000) {
		t.Fatal("uuid")
	}
}

func TestReserveExpiresAtLossTTL(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 1000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	bid := uuid.NewString()
	if !w.Reserve(user, camp, bid, PayShow, 1000) {
		t.Fatal("reserve")
	}
	now = start.Add(4 * time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 1000 || w.heldMicros.Load() != 1000 {
		t.Fatalf("early reserved %d held %d", reservedOf(w, user), w.heldMicros.Load())
	}
	now = start.Add(5 * time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 0 || w.heldMicros.Load() != 0 {
		t.Fatalf("expired reserved %d held %d", reservedOf(w, user), w.heldMicros.Load())
	}
	w.Release(bid)
	w.Win(bid)
	if reservedOf(w, user) != 0 || w.heldMicros.Load() != 0 {
		t.Fatal("second release")
	}
}

func TestWinHoldsUntilWinTTLOnce(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 1000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	bid := uuid.NewString()
	if !w.Reserve(user, camp, bid, PayShow, 1000) {
		t.Fatal("reserve")
	}
	w.Win(bid)
	now = start.Add(time.Minute)
	w.Win(bid)
	now = start.Add(6 * time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 1000 {
		t.Fatal("loss ttl must not free a win")
	}
	now = start.Add(30*time.Minute - time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 1000 {
		t.Fatal("early win ttl")
	}
	now = start.Add(30 * time.Minute)
	w.Expire(now)
	if reservedOf(w, user) != 0 || w.heldMicros.Load() != 0 {
		t.Fatalf("win ttl reserved %d held %d", reservedOf(w, user), w.heldMicros.Load())
	}
}

func TestShowClosesReserveBeforeTTL(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 1000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	bid := uuid.NewString()
	if !w.Reserve(user, camp, bid, PayShow, 1000) {
		t.Fatal("reserve")
	}
	if err := w.CommitShow(bid, user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	now = start.Add(5 * time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 0 || unsettledOf(w, user) != 1000 || len(w.box.Pending()) != 1 {
		t.Fatalf("reserved %d unsettled %d pending %d", reservedOf(w, user), unsettledOf(w, user), len(w.box.Pending()))
	}
}

func TestShowAfterExpiryStillCharges(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 10_000)
	fill(t, w, user, camp, 1000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	bid := uuid.NewString()
	if !w.Reserve(user, camp, bid, PayShow, 1000) {
		t.Fatal("reserve")
	}
	now = start.Add(5 * time.Second)
	w.Expire(now)
	if err := w.CommitShow(bid, user, camp, PayShow, 1000); err != nil {
		t.Fatal(err)
	}
	if reservedOf(w, user) != 0 || unsettledOf(w, user) != 1000 || len(w.box.Pending()) != 1 {
		t.Fatalf("late reserved %d unsettled %d pending %d", reservedOf(w, user), unsettledOf(w, user), len(w.box.Pending()))
	}
}

func TestReturnIdleGivesBackExpiredReserve(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 20_000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	const price = int64(1000)
	for i := 0; i < 3; i++ {
		now = start.Add(time.Duration(i) * time.Second)
		if w.Reserve(user, camp, uuid.NewString(), PayShow, price) {
			t.Fatal("lease is empty")
		}
	}
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = start
	for i := 0; i < 3; i++ {
		if !w.Reserve(user, camp, uuid.NewString(), PayShow, price) {
			t.Fatal("reserve")
		}
	}
	now = start.Add(5 * time.Second)
	w.Expire(now)
	if reservedOf(w, user) != 0 {
		t.Fatalf("reserved %d", reservedOf(w, user))
	}
	now = start.Add(w.cfg.Horizon + 3*time.Second)
	if err := w.ReturnIdle(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != price || view.Free != 20_000-price {
		t.Fatalf("%+v", view)
	}
}

func TestHorizonDropsOldSeconds(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 100_000)
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	now := start
	w.SetNow(func() time.Time { return now })
	var sum int64
	for sec := 0; sec < 3; sec++ {
		now = start.Add(time.Duration(sec) * time.Second)
		if w.Reserve(user, camp, uuid.NewString(), PayShow, 1000) {
			t.Fatal("no lease")
		}
		sum += 1000
	}
	if err := w.Refill(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != sum {
		t.Fatalf("leased %d want %d", view.Leased, sum)
	}
	now = start.Add(w.cfg.Horizon + 3*time.Second)
	if err = w.ReturnIdle(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err = w.View(context.Background(), user)
	if err != nil {
		t.Fatal(err)
	}
	if view.Leased != 1000 {
		t.Fatalf("cushion %d", view.Leased)
	}
}

func TestReserveWinReleaseExpireRace(t *testing.T) {
	w, _ := newWallet(t, "n1")
	user := uuid.New()
	camp := uuid.New()
	credit(t, w, user, 1_000_000)
	if err := w.Ensure(context.Background(), user, 100_000); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	var sec atomic.Int64
	sec.Store(start.Unix())
	w.SetNow(func() time.Time { return time.Unix(sec.Load(), 0).UTC() })
	var wg sync.WaitGroup
	for n := 0; n < 32; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				id := uuid.NewString()
				if !w.Reserve(user, camp, id, PayShow, 1) {
					continue
				}
				switch (n + i) % 4 {
				case 0:
					w.Release(id)
				case 1:
					w.Win(id)
				case 2:
					if err := w.CommitShow(id, user, camp, PayShow, 1); err != nil {
						t.Error(err)
					}
				default:
					w.Win(id)
					w.Release(id)
				}
			}
		}(n)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for s := int64(1); s <= 40; s++ {
			sec.Store(start.Unix() + s)
			w.Expire(time.Unix(sec.Load(), 0).UTC())
		}
	}()
	wg.Wait()
	sec.Store(start.Unix() + 40 + int64((31*time.Minute)/time.Second))
	w.Expire(time.Unix(sec.Load(), 0).UTC())
	if reservedOf(w, user) != 0 || w.heldMicros.Load() != 0 {
		t.Fatalf("reserved %d held %d", reservedOf(w, user), w.heldMicros.Load())
	}
}
