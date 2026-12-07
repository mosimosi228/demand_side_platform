package pipeline

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestBalanceStep(t *testing.T) {
	prevLoad := loadBuyCampaign
	prevCover := coverPrice
	t.Cleanup(func() {
		loadBuyCampaign = prevLoad
		coverPrice = prevCover
	})
	owner := uuid.New()
	loadBuyCampaign = func(context.Context, uuid.UUID) (buyCamp, error) {
		return buyCamp{owner: owner, cpm: 3}, nil
	}

	state := &State{CampaignID: uuid.New()}
	coverPrice = func(context.Context, uuid.UUID, int64) (bool, int64, int64, error) {
		return false, 0, 0, nil
	}
	if err := HasBalance(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	if len(state.Checks) != 1 || state.Checks[0].OK {
		t.Fatalf("empty %+v", state.Checks)
	}

	state = &State{CampaignID: uuid.New()}
	coverPrice = func(context.Context, uuid.UUID, int64) (bool, int64, int64, error) {
		return true, 0, 5_000, nil
	}
	if err := HasBalance(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	if len(state.Checks) != 1 || !state.Checks[0].OK {
		t.Fatalf("leased %+v", state.Checks)
	}

	state = &State{CampaignID: uuid.New()}
	coverPrice = func(_ context.Context, _ uuid.UUID, micros int64) (bool, int64, int64, error) {
		if micros != 3000 {
			t.Fatalf("price %d", micros)
		}
		return false, 1000, 0, nil
	}
	if err := HasBalance(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	if len(state.Checks) != 1 || state.Checks[0].OK {
		t.Fatalf("short %+v", state.Checks)
	}

	loadBuyCampaign = func(context.Context, uuid.UUID) (buyCamp, error) {
		return buyCamp{cpm: 3}, nil
	}
	state = &State{CampaignID: uuid.New()}
	if err := HasBalance(context.Background(), state); err != nil {
		t.Fatal(err)
	}

	if state.Checks[0].Code != "balance" || state.Checks[0].OK || state.Checks[0].Detail != "У кампании нет владельца" {
		t.Fatalf("owner %+v", state.Checks)
	}
}

func TestRunKeepsBalanceWithOtherSteps(t *testing.T) {
	prevLoad := loadBuyCampaign
	prevCover := coverPrice
	Reset()
	t.Cleanup(func() {
		loadBuyCampaign = prevLoad
		coverPrice = prevCover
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
	Add(HasBalance)
	loadBuyCampaign = func(context.Context, uuid.UUID) (buyCamp, error) {
		return buyCamp{owner: uuid.New(), cpm: 1}, nil
	}
	coverPrice = func(context.Context, uuid.UUID, int64) (bool, int64, int64, error) {
		return false, 0, 0, nil
	}
	result, err := Run(context.Background(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if result.CanBuy {
		t.Fatal("can buy")
	}
	if len(result.Checks) != 2 || result.Checks[0].Code != "creatives" || result.Checks[1].Code != "balance" {
		t.Fatalf("%+v", result.Checks)
	}
}
