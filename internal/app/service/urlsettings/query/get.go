package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Get returns URL settings for a creative.
func Get(ctx context.Context, creativeID uuid.UUID) (*mapping.UrlCreativeSetting, error) {
	row, err := db.Q.GetURLCreativeSettings(ctx, creativeID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
