package budget

import (
	"math/rand/v2"
	"sync/atomic"
	"unsafe"
)

// line занимает cache line, чтобы соседние шарды не мешали друг другу на CAS.
type line struct {
	n atomic.Int64
	_ [64 - unsafe.Sizeof(atomic.Int64{})]byte
}

type meter struct {
	shards []line
	unit   atomic.Int64
	daily  bool
}

func newMeter(n int, unit int64, daily bool) *meter {
	if n < 1 {
		n = 1
	}
	if unit < 1 {
		unit = 1
	}
	m := &meter{shards: make([]line, n), daily: daily}
	m.unit.Store(unit)
	return m
}

func (m *meter) setUnit(unit int64) {
	if unit < 1 {
		unit = 1
	}
	m.unit.Store(unit)
}

func (m *meter) total() int64 {
	var sum int64
	for i := range m.shards {
		sum += m.shards[i].n.Load()
	}
	return sum
}

func (m *meter) live(need int64) int {
	if need < 1 {
		need = 1
	}
	n := 0
	for i := range m.shards {
		if m.shards[i].n.Load() >= need {
			n++
		}
	}
	return n
}

func casSub(v *atomic.Int64, need int64) bool {
	for {
		cur := v.Load()
		if cur < need {
			return false
		}
		if v.CompareAndSwap(cur, cur-need) {
			return true
		}
	}
}

func (m *meter) take(need int64) (int, bool) {
	if need <= 0 {
		return -1, true
	}
	var live []int
	for i := range m.shards {
		if m.shards[i].n.Load() >= need {
			live = append(live, i)
		}
	}
	if len(live) == 0 {
		return -1, false
	}
	start := rand.IntN(len(live))
	tries := 3
	if tries > len(live) {
		tries = len(live)
	}
	for t := 0; t < tries; t++ {
		i := live[(start+t)%len(live)]
		if casSub(&m.shards[i].n, need) {
			return i, true
		}
	}
	return -1, false
}

func (m *meter) give(i int, amount int64) {
	if amount <= 0 || i < 0 || i >= len(m.shards) {
		return
	}
	m.shards[i].n.Add(amount)
}

func (m *meter) dump() int64 {
	var sum int64
	for i := range m.shards {
		sum += m.shards[i].n.Swap(0)
	}
	return sum
}

func (m *meter) spread(total int64) {
	if total < 0 {
		total = 0
	}
	n := len(m.shards)
	unit := m.unit.Load()
	if unit < 1 {
		unit = 1
	}
	live := int(total / unit)
	if live > n {
		live = n
	}
	if live < 1 {
		for i := 0; i < n; i++ {
			if i == 0 {
				m.shards[0].n.Store(total)
			} else {
				m.shards[i].n.Store(0)
			}
		}
		return
	}
	base := total / int64(live)
	rem := total % int64(live)
	for i := 0; i < n; i++ {
		if i < live {
			v := base
			if i == live-1 {
				v += rem
			}
			m.shards[i].n.Store(v)
			continue
		}
		m.shards[i].n.Store(0)
	}
}
