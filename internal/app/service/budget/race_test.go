package budget

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"ad-network/demand/internal/domain"
)

func TestRaceTakeReleaseCommit(t *testing.T) {
	b := testBook(16, NewMemory())
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 300_000, 0, 0)
	var wg sync.WaitGroup
	for n := 0; n < 32; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := Key{ID: string(rune('A'+n%26)) + string(rune('0'+n%10))}
			q := QuoteOf(c, 3)
			if b.Take(key, q) {
				if n%2 == 0 {
					b.Release(key)
				} else {
					b.CommitShow(key)
				}
			}
		}(n)
	}
	wg.Wait()
	free := b.Free(1).Money
	if free < 0 {
		t.Fatalf("neg %d", free)
	}
	if free > 300_000 {
		t.Fatalf("over %d", free)
	}
}

func TestHeldMatchesOpenSlots(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Limits.ShowDay = 20
	c.Limits.Set |= domain.LimitShowDay
	b.PutFree(c, 100_000, 20, 0)
	if !b.Take(Key{ID: "a"}, QuoteOf(c, 3)) || !b.Take(Key{ID: "b"}, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	if !heldMatches(b, 1) {
		t.Fatal("after take")
	}
	b.Release(Key{ID: "a"})
	if !heldMatches(b, 1) {
		t.Fatal("after release")
	}
	b.CommitShow(Key{ID: "b"})
	if !heldMatches(b, 1) {
		t.Fatal("after show")
	}
	camp := b.campBit(1)
	if camp.heldMoney.Load() != 0 || camp.heldShow.Load() != 0 || camp.heldClick.Load() != 0 {
		t.Fatalf("left %d %d %d", camp.heldMoney.Load(), camp.heldShow.Load(), camp.heldClick.Load())
	}
}

func TestShutdownClosesOpenSlot(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 12_000, 0, 0)
	if !b.Take(Key{ID: "open"}, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	if err := b.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	s, ok := b.holds.Get("open")
	if !ok || !s.closed || s.openMoney != 0 {
		t.Fatalf("%+v %v", s, ok)
	}
	if b.campBit(1).heldMoney.Load() != 0 {
		t.Fatal("held")
	}
}

func heldMatches(b *Book, bit uint32) bool {
	var money, show, click int64
	b.holds.Range(func(_ string, s *slot) {
		if s.bitID != bit || s.closed {
			return
		}
		money += s.openMoney
		show += s.openShow
		click += s.openClick
	})
	c := b.campBit(bit)
	if c == nil {
		return false
	}
	return c.heldMoney.Load() == money && c.heldShow.Load() == show && c.heldClick.Load() == click
}

func TestRaceExpiryWheel(t *testing.T) {
	b := testBook(16, NewMemory())
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 50_000_000, 0, 0)
	ctx := context.Background()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 30; i++ {
			b.Advance(time.Second)
			b.Tick(ctx)
		}
	}()
	for n := 0; n < 32; n++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for i := 0; i < 40; i++ {
				key := Key{ID: fmt.Sprintf("%d-%d", n, i)}
				if !b.Take(key, QuoteOf(c, 3)) {
					continue
				}
				switch i % 4 {
				case 0:
					b.Release(key)
				case 1:
					b.ExtendWin(key)
				case 2:
					b.CommitShow(key)
				default:
					b.ExtendWin(key)
					b.CommitShow(key)
				}
			}
		}(n)
	}
	wg.Wait()
	b.Advance(31 * time.Minute)
	b.Tick(ctx)
	if got := b.campBit(1).heldMoney.Load(); got != 0 {
		t.Fatalf("held %d", got)
	}
}
