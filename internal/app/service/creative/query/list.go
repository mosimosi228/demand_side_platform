package query

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns one page of creatives for a campaign.
func List(ctx context.Context, campaignID uuid.UUID, limit, offset int) ([]*mapping.CampaignsCreative, int64, error) {
	total, err := db.Q.CountCreativesByCampaign(ctx, campaignID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListCreativesByCampaign(ctx, mapping.ListCreativesByCampaignParams{
		CampaignID: campaignID,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	if total > math.MaxInt64 {
		return rows, math.MaxInt64, nil
	}
	return rows, int64(total), nil
}
