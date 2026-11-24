package pipeline

import (
	"context"

	"ad-network/demand/internal/infra/db"
)

// HasAuction records whether the campaign is linked to at least one active auction.
func HasAuction(ctx context.Context, state *State) error {
	ok, err := db.Q.CampaignHasActiveAuction(ctx, state.CampaignID)
	if err != nil {
		return err
	}
	check := Check{Code: "auctions", OK: ok, Detail: "Нет связи с активным аукционом"}
	if check.OK {
		check.Detail = "Есть связь с активным аукционом"
	}
	state.Checks = append(state.Checks, check)
	return nil
}
