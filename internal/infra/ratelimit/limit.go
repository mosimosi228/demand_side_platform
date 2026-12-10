package ratelimit

import (
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/httprate"
	"github.com/google/uuid"
)

type gate struct {
	limit  int
	window time.Duration
	lim    *httprate.RateLimiter
}

var (
	mu    sync.Mutex
	gates = map[uuid.UUID]*gate{}
)

// Allow пускает запрос аукциона. limit не больше нуля — лимитер выключен.
// Счётчик живёт в памяти этой ноды. Ключ — id аукциона.
func Allow(id uuid.UUID, limit, window int32) bool {
	if id == uuid.Nil || limit <= 0 {
		return true
	}
	win := time.Duration(window) * time.Second
	if win < time.Second {
		win = time.Second
	}
	lim := limiter(id, int(limit), win)
	w := &headWriter{h: make(http.Header)}
	r, err := http.NewRequest(http.MethodPost, "http://auction.local/bid", nil)
	if err != nil {
		return false
	}
	return !lim.OnLimit(w, r, id.String())
}

// Forget сбрасывает счётчик аукциона вместе с его кешем.
func Forget(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	mu.Lock()
	delete(gates, id)
	mu.Unlock()
}

func limiter(id uuid.UUID, limit int, window time.Duration) *httprate.RateLimiter {
	mu.Lock()
	defer mu.Unlock()
	if g := gates[id]; g != nil && g.limit == limit && g.window == window {
		return g.lim
	}
	lim := httprate.NewRateLimiter(limit, window)
	gates[id] = &gate{limit: limit, window: window, lim: lim}
	return lim
}

type headWriter struct {
	h http.Header
}

func (w *headWriter) Header() http.Header { return w.h }

func (w *headWriter) Write(p []byte) (int, error) { return len(p), nil }

func (w *headWriter) WriteHeader(int) {}
