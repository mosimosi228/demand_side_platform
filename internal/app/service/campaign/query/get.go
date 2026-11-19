package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// GetAny returns a campaign without checking the owner.
func GetAny(ctx context.Context, id uuid.UUID) (*mapping.Campaign, error) {
	row, err := db.Q.GetCampaign(ctx, id)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}

// Get returns one campaign owned by ownerID. A campaign of another person is not found.
func Get(ctx context.Context, id, ownerID uuid.UUID) (*mapping.Campaign, error) {
	row, err := db.Q.GetCampaignByOwner(ctx, mapping.GetCampaignByOwnerParams{
		ID:      id,
		OwnerID: &ownerID,
	})
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
