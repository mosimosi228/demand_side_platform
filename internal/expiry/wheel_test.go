package expiry

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func hashInt(k int) uint64 { return uint64(k) }

func newTest(now int64) *Wheel[int, int] {
	return New[int, int](8, time.Minute, hashInt, now)
}

func TestPutExpiresOnItsSecond(t *testing.T) {
	w := newTest(100)
	if !w.Put(1, 10, 105) {
		t.Fatal("put")
	}
	if w.Put(1, 11, 105) {
		t.Fatal("dup")
	}
	if w.Len() != 1 {
		t.Fatalf("len %d", w.Len())
	}
	var got []int
	w.Advance(104, func(k int, v *int) (int64, bool) {
		got = append(got, k)
		return 0, false
	})
	if len(got) != 0 || w.Len() != 1 {
		t.Fatalf("early %v len %d", got, w.Len())
	}
	w.Advance(105, func(k int, v *int) (int64, bool) {
		got = append(got, *v)
		return 0, false
	})
	if len(got) != 1 || got[0] != 10 || w.Len() != 0 {
		t.Fatalf("due %v len %d", got, w.Len())
	}
}

func TestUpdateMovesDeadline(t *testing.T) {
	w := newTest(0)
	if !w.Put(7, 1, 5) {
		t.Fatal("put")
	}
	if !w.Update(7, func(v *int, until int64) (int64, bool) {
		*v = 2
		return 12, true
	}) {
		t.Fatal("update")
	}
	if w.Update(8, func(v *int, until int64) (int64, bool) { return 0, false }) {
		t.Fatal("missing")
	}
	var got int
	w.Advance(5, func(k int, v *int) (int64, bool) {
		got++
		return 0, false
	})
	if got != 0 || w.Len() != 1 {
		t.Fatalf("moved early %d", got)
	}
	w.Advance(12, func(k int, v *int) (int64, bool) {
		got = *v
		return 0, false
	})
	if got != 2 || w.Len() != 0 {
		t.Fatalf("got %d len %d", got, w.Len())
	}
}

func TestUpdateDrops(t *testing.T) {
	w := newTest(0)
	w.Put(1, 1, 4)
	w.Update(1, func(v *int, until int64) (int64, bool) { return 0, false })
	if w.Len() != 0 {
		t.Fatal("len")
	}
	n := 0
	w.Advance(4, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 0 {
		t.Fatal("advance saw deleted")
	}
}

func TestDeleteBeforeDue(t *testing.T) {
	w := newTest(0)
	w.Put(3, 9, 10)
	v, ok := w.Delete(3)
	if !ok || v != 9 {
		t.Fatalf("delete %v %v", v, ok)
	}
	if _, ok = w.Delete(3); ok {
		t.Fatal("second")
	}
	n := 0
	w.Advance(10, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 0 || w.Len() != 0 {
		t.Fatalf("n %d len %d", n, w.Len())
	}
}

func TestCatchUpTenSeconds(t *testing.T) {
	w := newTest(0)
	w.Put(1, 1, 3)
	w.Put(2, 2, 8)
	w.Put(3, 3, 15)
	var got []int
	w.Advance(10, func(k int, v *int) (int64, bool) {
		got = append(got, k)
		return 0, false
	})
	if len(got) != 2 || w.Len() != 1 {
		t.Fatalf("got %v len %d", got, w.Len())
	}
	if _, ok := w.Get(3); !ok {
		t.Fatal("future dropped")
	}
}

func TestCatchUpLongerThanWheel(t *testing.T) {
	w := New[int, int](4, 4*time.Second, hashInt, 0)
	if !w.Put(1, 1, 2) {
		t.Fatal("put")
	}
	n := 0
	w.Advance(100, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 1 || w.Len() != 0 {
		t.Fatalf("n %d len %d", n, w.Len())
	}
}

func TestClampWindow(t *testing.T) {
	w := New[int, int](4, 10*time.Second, hashInt, 1000)
	// slots = pow2(10+2) = 16, окно [1001, 1015]
	if !w.Put(1, 1, 0) {
		t.Fatal("put")
	}
	n := 0
	w.Advance(1001, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 1 {
		t.Fatalf("early clamp %d", n)
	}
	if !w.Put(2, 2, 5000) {
		t.Fatal("put far")
	}
	// После Advance часы стоят на 1001, окно до 1001+16-1.
	n = 0
	w.Advance(1015, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 0 || w.Len() != 1 {
		t.Fatalf("before max n %d len %d", n, w.Len())
	}
	w.Advance(1016, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 1 || w.Len() != 0 {
		t.Fatalf("at max n %d len %d", n, w.Len())
	}
}

func TestKeepRelinks(t *testing.T) {
	w := newTest(0)
	w.Put(1, 1, 3)
	w.Advance(3, func(k int, v *int) (int64, bool) {
		return 8, true
	})
	if w.Len() != 1 {
		t.Fatal("dropped")
	}
	n := 0
	w.Advance(7, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 0 {
		t.Fatal("early")
	}
	w.Advance(8, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 1 || w.Len() != 0 {
		t.Fatalf("n %d len %d", n, w.Len())
	}
}

func TestDrainAndRange(t *testing.T) {
	w := newTest(0)
	w.Put(1, 10, 5)
	w.Put(2, 20, 6)
	sum := 0
	w.Range(func(k int, v *int) { sum += *v })
	if sum != 30 || w.Len() != 2 {
		t.Fatalf("range %d", sum)
	}
	n := 0
	w.Drain(func(k int, v int) { n += v })
	if n != 30 || w.Len() != 0 {
		t.Fatalf("drain %d len %d", n, w.Len())
	}
}

func TestSyncRewindsClock(t *testing.T) {
	w := newTest(500)
	w.Sync(100)
	if w.Now() != 100 {
		t.Fatalf("now %d", w.Now())
	}
	w.Put(1, 1, 103)
	n := 0
	w.Advance(103, func(k int, v *int) (int64, bool) {
		n++
		return 0, false
	})
	if n != 1 {
		t.Fatalf("n %d", n)
	}
}

func TestParallelOnce(t *testing.T) {
	const keys = 2000
	w := New[int, int](32, time.Minute, hashInt, 0)
	var fate [keys]atomic.Int32
	var bad atomic.Int32
	mark := func(k int) {
		if fate[k].Add(1) != 1 {
			bad.Add(1)
		}
	}
	var stop atomic.Bool
	var adv sync.WaitGroup
	adv.Add(1)
	go func() {
		defer adv.Done()
		for sec := int64(1); !stop.Load(); sec++ {
			cur := sec
			w.Advance(cur, func(k int, v *int) (int64, bool) {
				mark(k)
				return 0, false
			})
			if sec > 1_000_000 {
				return
			}
		}
	}()
	var workers sync.WaitGroup
	for g := 0; g < 32; g++ {
		workers.Add(1)
		go func(g int) {
			defer workers.Done()
			for k := g; k < keys; k += 32 {
				until := int64(20 + k%30)
				if !w.Put(k, k, until) {
					bad.Add(1)
					continue
				}
				if k%4 == 0 {
					w.Update(k, func(v *int, until int64) (int64, bool) {
						return until + 5, true
					})
				}
				if k%6 == 0 {
					if _, ok := w.Delete(k); ok {
						mark(k)
					}
				}
			}
		}(g)
	}
	workers.Wait()
	stop.Store(true)
	adv.Wait()
	w.Advance(1_000_000, func(k int, v *int) (int64, bool) {
		mark(k)
		return 0, false
	})
	w.Drain(func(k int, v int) { mark(k) })
	if bad.Load() != 0 {
		t.Fatalf("bad %d", bad.Load())
	}
	if w.Len() != 0 {
		t.Fatalf("len %d", w.Len())
	}
	for i := 0; i < keys; i++ {
		if fate[i].Load() != 1 {
			t.Fatalf("key %d fate %d", i, fate[i].Load())
		}
	}
}
