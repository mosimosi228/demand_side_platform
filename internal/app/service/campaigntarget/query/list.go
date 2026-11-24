package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает таргеты одной кампании.
func List(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignTarget, error) {
	return db.Q.ListCampaignTargetsByCampaign(ctx, campaignID)
}
