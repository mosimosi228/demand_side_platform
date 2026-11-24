package pipeline

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

// Check is one buy-readiness step.
type Check struct {
	Code   string `json:"code"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// Result says whether the campaign can buy and lists every step.
type Result struct {
	CanBuy bool    `json:"can_buy"`
	Checks []Check `json:"checks"`
}

// State is one campaign walking the buy pipeline.
type State struct {
	CampaignID uuid.UUID
	Checks     []Check
}

var (
	mu    sync.Mutex
	steps []func(context.Context, *State) error
)

// Add appends one buy-check step. The next check is registered here, not in the service.
func Add(step func(context.Context, *State) error) {
	if step == nil {
		return
	}
	mu.Lock()
	steps = append(steps, step)
	mu.Unlock()
}

// Reset drops the buy pipeline steps.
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

// Run walks every registered step. A failed check stays in the list; a database error stops the walk.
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
