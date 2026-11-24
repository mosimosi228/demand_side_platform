package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Get возвращает настройки display креатива.
func Get(ctx context.Context, creativeID uuid.UUID) (*mapping.DisplayCreativeSetting, error) {
	row, err := db.Q.GetDisplayCreativeSettings(ctx, creativeID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
