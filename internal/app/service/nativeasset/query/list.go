package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает ассеты одного креатива.
func List(ctx context.Context, creativeID uuid.UUID) ([]*mapping.NativeCreativeAsset, error) {
	return db.Q.ListNativeCreativeAssets(ctx, creativeID)
}
