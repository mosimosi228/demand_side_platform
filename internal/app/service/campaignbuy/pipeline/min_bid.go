package pipeline

import (
	"context"

	"ad-network/demand/internal/infra/db"
)

// ClearsMinBid записывает, проходит ли CPM кампании floor хотя бы на одном активном связанном аукционе.
func ClearsMinBid(ctx context.Context, state *State) error {
	ok, err := db.Q.CampaignClearsActiveAuctionFloor(ctx, state.CampaignID)
	if err != nil {
		return err
	}
	check := Check{
		Code:   "min_bid",
		OK:     ok,
		Detail: "Нет активного аукциона выше минимальной ставки",
	}
	if check.OK {
		check.Detail = "Выше минимальной ставки хотя бы на одном активном аукционе"
	}
	state.Checks = append(state.Checks, check)
	return nil
}
