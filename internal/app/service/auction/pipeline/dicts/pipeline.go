package dicts

import (
	"context"
	"sync"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

var (
	mu    sync.Mutex
	steps []func(context.Context, *state) error
)

type state struct {
	Bid   *openrtb2.BidRequest
	Facts domain.BidRequestFacts
}

type ctxKey struct{}

// Add добавляет шаг пайплайна справочников.
func Add(step func(context.Context, *state) error) {
	if step == nil {
		return
	}

	mu.Lock()
	steps = append(steps, step)
	mu.Unlock()
}

// Apply прогоняет пайплайн справочников и кладёт факты в контекст.
func Apply(ctx context.Context, bidRequest *openrtb2.BidRequest) (context.Context, error) {
	mu.Lock()
	pipeline := append([]func(context.Context, *state) error(nil), steps...)
	mu.Unlock()

	current := &state{Bid: bidRequest}

	for _, step := range pipeline {
		if err := step(ctx, current); err != nil {
			return ctx, err
		}
	}

	return context.WithValue(ctx, ctxKey{}, current.Facts), nil
}

// Facts возвращает факты справочников, которые записал Apply.
func Facts(ctx context.Context) (domain.BidRequestFacts, bool) {
	facts, ok := ctx.Value(ctxKey{}).(domain.BidRequestFacts)

	return facts, ok
}
