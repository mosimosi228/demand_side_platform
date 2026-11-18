package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns event trackers of one creative.
func List(ctx context.Context, creativeID uuid.UUID) ([]*mapping.NativeCreativeEventtracker, error) {
	return db.Q.ListNativeCreativeEventtrackers(ctx, creativeID)
}
