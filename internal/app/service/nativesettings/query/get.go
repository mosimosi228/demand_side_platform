package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Get возвращает настройки native креатива.
func Get(ctx context.Context, creativeID uuid.UUID) (*mapping.NativeCreativeSetting, error) {
	row, err := db.Q.GetNativeCreativeSettings(ctx, creativeID)
	if err != nil {
		return nil, db.MapRead(err)
	}
	return row, nil
}
