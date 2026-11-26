package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// GetAny возвращает кампанию без проверки владельца.
func GetAny(ctx context.Context, id uuid.UUID) (*mapping.Campaign, error) {
	row, err := db.Q.GetCampaign(ctx, id)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}

// ListIDs возвращает id кампаний. ownerID nil — все.
func ListIDs(ctx context.Context, ownerID *uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.Q.ListCampaignIDs(ctx, ownerID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	if rows == nil {
		return []uuid.UUID{}, nil
	}
	return rows, nil
}

// Get возвращает одну кампанию владельца ownerID. Кампания другого человека — not found.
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
