package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns targets of one campaign.
func List(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignTarget, error) {
	return db.Q.ListCampaignTargetsByCampaign(ctx, campaignID)
}
