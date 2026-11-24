package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает лимиты одной кампании.
func List(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignLimit, error) {
	return db.Q.ListCampaignLimits(ctx, campaignID)
}
