package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Get returns video settings for a creative.
func Get(ctx context.Context, creativeID uuid.UUID) (*mapping.VideoCreativeSetting, error) {
	row, err := db.Q.GetVideoCreativeSettings(ctx, creativeID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
