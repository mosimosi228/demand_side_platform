package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Get возвращает один креатив.
func Get(ctx context.Context, id uuid.UUID) (*mapping.CampaignsCreative, error) {
	row, err := db.Q.GetCreative(ctx, id)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
