package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// ListByAuction возвращает связи одного аукциона.
func ListByAuction(ctx context.Context, auctionID uuid.UUID) ([]*mapping.CampaignsAuction, error) {
	return db.Q.ListCampaignAuctionsByAuction(ctx, auctionID)
}

// ListByCampaign возвращает связи одной кампании.
func ListByCampaign(ctx context.Context, campaignID uuid.UUID) ([]*mapping.CampaignsAuction, error) {
	return db.Q.ListCampaignAuctionsByCampaign(ctx, campaignID)
}
