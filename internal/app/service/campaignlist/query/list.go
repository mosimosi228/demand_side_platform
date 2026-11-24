package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает строки вайтлиста и блеклиста одной кампании.
func List(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignList, error) {
	return db.Q.ListCampaignListsByCampaign(ctx, campaignID)
}
