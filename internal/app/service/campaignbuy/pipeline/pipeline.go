package pipeline

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

// Check — один шаг готовности к покупке.
type Check struct {
	Code   string `json:"code"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Result говорит, может ли кампания покупать, и перечисляет каждый шаг.
type Result struct {
	CanBuy bool    `json:"can_buy"`
	Checks []Check `json:"checks"`
}

// State — одна кампания, идущая по пайплайну покупки.
type State struct {
	CampaignID uuid.UUID
	Checks     []Check
}

var (
	mu    sync.Mutex
	steps []func(context.Context, *State) error
)

// Add добавляет шаг проверки покупки. Следующая проверка регистрируется здесь, не в сервисе.
func Add(step func(context.Context, *State) error) {
	if step == nil {
		return
	}
	mu.Lock()
	steps = append(steps, step)
	mu.Unlock()
}

// Reset сбрасывает шаги пайплайна покупки.
func Reset() {
	mu.Lock()
	steps = nil
	mu.Unlock()
}

func list() []func(context.Context, *State) error {
	mu.Lock()
	pipeline := append([]func(context.Context, *State) error(nil), steps...)
	mu.Unlock()
	return pipeline
}

// Run проходит каждый зарегистрированный шаг. Неуспешная проверка остаётся в списке; ошибка базы останавливает проход.
func Run(ctx context.Context, campaignID uuid.UUID) (Result, error) {
	state := &State{CampaignID: campaignID}
	for _, step := range list() {
		if err := step(ctx, state); err != nil {
			return Result{}, err
		}
	}
	canBuy := len(state.Checks) > 0
	for _, check := range state.Checks {
		if !check.OK {
			canBuy = false
			break
		}
	}
	return Result{CanBuy: canBuy, Checks: state.Checks}, nil
}
