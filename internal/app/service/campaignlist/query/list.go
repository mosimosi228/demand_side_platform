package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns whitelist and blacklist rows of one campaign.
func List(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignList, error) {
	return db.Q.ListCampaignListsByCampaign(ctx, campaignID)
}
