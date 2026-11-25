package budget

import (
	"sync"
	"testing"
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
			key := Key{RequestID: string(rune('A' + n%26)), ImpID: string(rune('0' + n%10))}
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
