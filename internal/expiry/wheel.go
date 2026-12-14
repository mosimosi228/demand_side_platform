// Package expiry — колесо сроков. Шард и корзина по секунде, без обхода всех записей.
// Под мьютексом шарда нельзя брать другие мьютексы и нельзя ходить в базу:
// колбэк только меняет значение и складывает суммы в локальный срез.
package expiry

import (
	"sync"
	"sync/atomic"
	"time"
)

type node[K comparable, V any] struct {
	key        K
	val        V
	until      int64
	prev, next *node[K, V]
}

type shard[K comparable, V any] struct {
	mu    sync.Mutex
	by    map[K]*node[K, V]
	wheel []*node[K, V]
	mask  int64
}

// Wheel хранит значения до секунды until. Часы двигают Sync и Advance, не time.Now.
type Wheel[K comparable, V any] struct {
	shards    []shard[K, V]
	shardMask uint64
	hash      func(K) uint64
	tick      sync.Mutex
	last      int64
	clock     atomic.Int64
	count     atomic.Int64
}

// New строит колесо. Длина — степень двойки не меньше горизонта в секундах.
// shards <= 0 даёт 256. hash выбирает шард.
func New[K comparable, V any](shards int, horizon time.Duration, hash func(K) uint64, now int64) *Wheel[K, V] {
	if hash == nil {
		panic("expiry: hash is nil")
	}
	if shards <= 0 {
		shards = 256
	}
	shards = pow2(shards)
	n := slotsFor(horizon)
	w := &Wheel[K, V]{
		shards:    make([]shard[K, V], shards),
		shardMask: uint64(shards - 1),
		hash:      hash,
		last:      now,
	}
	w.clock.Store(now)
	for i := range w.shards {
		w.shards[i].by = map[K]*node[K, V]{}
		w.shards[i].wheel = make([]*node[K, V], n)
		w.shards[i].mask = int64(n - 1)
	}
	return w
}

func pow2(n int) int {
	p := 2
	for p < n {
		if p > 1<<30 {
			return p
		}
		p <<= 1
	}
	return p
}

func slotsFor(h time.Duration) int {
	sec := int(h / time.Second)
	if h%time.Second != 0 {
		sec++
	}
	return pow2(sec + 2)
}

func (w *Wheel[K, V]) shard(k K) *shard[K, V] {
	return &w.shards[w.hash(k)&w.shardMask]
}

// Now — секунда часов колеса.
func (w *Wheel[K, V]) Now() int64 {
	return w.clock.Load()
}

// Sync ставит часы на now. Назад сдвигает и курсор тика, вперёд курсор не трогает:
// просроченное заберёт следующий Advance.
func (w *Wheel[K, V]) Sync(now int64) {
	w.tick.Lock()
	if now < w.last {
		w.last = now
	}
	w.clock.Store(now)
	w.tick.Unlock()
}

func (w *Wheel[K, V]) clamp(until int64) int64 {
	now := w.clock.Load()
	if until < now+1 {
		until = now + 1
	}
	max := now + int64(len(w.shards[0].wheel)) - 1
	if until > max {
		until = max
	}
	return until
}

func (s *shard[K, V]) link(n *node[K, V]) {
	i := n.until & s.mask
	head := s.wheel[i]
	n.prev = nil
	n.next = head
	if head != nil {
		head.prev = n
	}
	s.wheel[i] = n
}

func (s *shard[K, V]) unlink(n *node[K, V]) {
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		s.wheel[n.until&s.mask] = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	}
	n.prev, n.next = nil, nil
}

// Put кладёт значение. false — ключ уже есть, колесо не меняется.
func (w *Wheel[K, V]) Put(k K, v V, until int64) bool {
	s := w.shard(k)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.by[k]; ok {
		return false
	}
	n := &node[K, V]{key: k, val: v, until: w.clamp(until)}
	s.by[k] = n
	s.link(n)
	w.count.Add(1)
	return true
}

// Update вызывает fn под мьютексом шарда. keep=false удаляет запись.
// Новый срок переносит её в другую корзину. false — ключа нет.
func (w *Wheel[K, V]) Update(k K, fn func(v *V, until int64) (int64, bool)) bool {
	s := w.shard(k)
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.by[k]
	if n == nil {
		return false
	}
	until, keep := fn(&n.val, n.until)
	if !keep {
		s.unlink(n)
		delete(s.by, k)
		w.count.Add(-1)
		return true
	}
	until = w.clamp(until)
	if until != n.until {
		s.unlink(n)
		n.until = until
		s.link(n)
	}
	return true
}

// Delete снимает ключ и возвращает значение.
func (w *Wheel[K, V]) Delete(k K) (V, bool) {
	s := w.shard(k)
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.by[k]
	if n == nil {
		var zero V
		return zero, false
	}
	s.unlink(n)
	delete(s.by, k)
	w.count.Add(-1)
	return n.val, true
}

// Get копирует значение. Колесо не меняется.
func (w *Wheel[K, V]) Get(k K) (V, bool) {
	s := w.shard(k)
	s.mu.Lock()
	defer s.mu.Unlock()
	n := s.by[k]
	if n == nil {
		var zero V
		return zero, false
	}
	return n.val, true
}

// Advance забирает корзины от прошлой секунды до now включительно.
// После простоя длиннее колеса — один оборот, не больше.
// fn под мьютексом шарда: keep=false удаляет, keep=true оставляет до newUntil.
// last двигает только эта функция, и только пока держит tick.
func (w *Wheel[K, V]) Advance(now int64, fn func(k K, v *V) (int64, bool)) {
	w.tick.Lock()
	defer w.tick.Unlock()
	if now <= w.last {
		if now < w.last {
			w.last = now
		}
		w.clock.Store(now)
		return
	}
	w.clock.Store(now)
	size := int64(len(w.shards[0].wheel))
	from := w.last + 1
	if now-from >= size {
		from = now - size + 1
	}
	for i := range w.shards {
		s := &w.shards[i]
		s.mu.Lock()
		for sec := from; sec <= now; sec++ {
			for n := s.wheel[sec&s.mask]; n != nil; {
				next := n.next
				if n.until <= now {
					until, keep := fn(n.key, &n.val)
					if !keep {
						s.unlink(n)
						delete(s.by, n.key)
						w.count.Add(-1)
					} else {
						if until <= now {
							until = now + 1
						}
						until = w.clamp(until)
						if until != n.until {
							s.unlink(n)
							n.until = until
							s.link(n)
						}
					}
				}
				n = next
			}
		}
		s.mu.Unlock()
	}
	w.last = now
}

// Drain забирает все записи и вызывает fn уже без мьютекса шарда.
func (w *Wheel[K, V]) Drain(fn func(k K, v V)) {
	for i := range w.shards {
		s := &w.shards[i]
		s.mu.Lock()
		type item struct {
			k K
			v V
		}
		items := make([]item, 0, len(s.by))
		for k, n := range s.by {
			items = append(items, item{k, n.val})
		}
		n := int64(len(s.by))
		s.by = map[K]*node[K, V]{}
		clear(s.wheel)
		if n != 0 {
			w.count.Add(-n)
		}
		s.mu.Unlock()
		for _, it := range items {
			fn(it.k, it.v)
		}
	}
}

// Range вызывает fn под мьютексом шарда. fn не берёт другие мьютексы и не зовёт колесо.
func (w *Wheel[K, V]) Range(fn func(k K, v *V)) {
	for i := range w.shards {
		s := &w.shards[i]
		s.mu.Lock()
		for k, n := range s.by {
			fn(k, &n.val)
		}
		s.mu.Unlock()
	}
}

// Len — сколько записей сейчас в колесе.
func (w *Wheel[K, V]) Len() int {
	return int(w.count.Load())
}
