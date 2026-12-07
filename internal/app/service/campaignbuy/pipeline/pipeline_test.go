package pipeline

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestRunKeepsEveryCheck(t *testing.T) {
	Reset()
	t.Cleanup(func() {
		Reset()
		Add(HasCreatives)
		Add(HasAuction)
		Add(ClearsMinBid)
		Add(WithinSchedule)
		Add(HasBalance)
	})
	Add(func(_ context.Context, state *State) error {
		state.Checks = append(state.Checks, Check{Code: "creatives", OK: false, Detail: "Нет креативов"})
		return nil
	})
	Add(func(_ context.Context, state *State) error {
		state.Checks = append(state.Checks, Check{Code: "auctions", OK: true, Detail: "Есть связь с активным аукционом"})
		return nil
	})
	Add(func(_ context.Context, state *State) error {
		state.Checks = append(state.Checks, Check{Code: "min_bid", OK: true, Detail: "Выше минимальной ставки хотя бы на одном активном аукционе"})
		return nil
	})

	result, err := Run(context.Background(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if result.CanBuy {
		t.Fatal("can buy")
	}
	if len(result.Checks) != 3 ||
		result.Checks[0].Code != "creatives" ||
		result.Checks[1].Code != "auctions" ||
		result.Checks[2].Code != "min_bid" {
		t.Fatalf("checks: %+v", result.Checks)
	}
}
