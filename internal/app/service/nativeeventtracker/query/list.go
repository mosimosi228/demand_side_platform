package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает трекеры событий одного креатива.
func List(ctx context.Context, creativeID uuid.UUID) ([]*mapping.NativeCreativeEventtracker, error) {
	return db.Q.ListNativeCreativeEventtrackers(ctx, creativeID)
}
