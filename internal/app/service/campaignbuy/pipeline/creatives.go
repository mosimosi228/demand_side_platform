package pipeline

import (
	"context"

	"ad-network/demand/internal/infra/db"
)

// HasCreatives records whether the campaign has at least one creative.
func HasCreatives(ctx context.Context, state *State) error {
	count, err := db.Q.CountCreativesByCampaign(ctx, state.CampaignID)
	if err != nil {
		return err
	}
	check := Check{Code: "creatives", OK: count > 0, Detail: "Нет креативов"}
	if check.OK {
		check.Detail = "Креативов больше нуля"
	}
	state.Checks = append(state.Checks, check)
	return nil
}
