package stat

import (
	"context"
	"sync"
	"time"
)

var (
	mu   sync.Mutex
	live *Runtime
)

// Runtime — стата этого процесса.
type Runtime struct {
	Look *Lookup
	Buf  Buffer
	Read Reader
	Loc  *time.Location
}

// Set сохраняет runtime процесса.
func Set(r *Runtime) {
	mu.Lock()
	live = r
	mu.Unlock()
}

// Current живой runtime. Без него события после ответа ничего не пишут.
func Current() *Runtime {
	mu.Lock()
	defer mu.Unlock()
	return live
}

// Loop сбрасывает буфер, пока ctx жив.
func (r *Runtime) Loop(ctx context.Context) {
	if r == nil || r.Buf == nil {
		return
	}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			r.Buf.Flush()
			return
		case <-tick.C:
			r.Buf.Flush()
		}
	}
}

// Day режет now до календарного дня зоны.
func (r *Runtime) Day(now time.Time) time.Time {
	loc := time.UTC
	if r != nil && r.Loc != nil {
		loc = r.Loc
	}
	t := now.In(loc)
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}
