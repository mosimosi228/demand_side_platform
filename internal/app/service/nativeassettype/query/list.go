package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns default IAB types plus codes of one auction.
func List(ctx context.Context, auctionID uuid.UUID) ([]*mapping.NativeAssetType, error) {
	if auctionID == uuid.Nil {
		return db.Q.ListDefaultNativeAssetTypes(ctx)
	}
	return db.Q.ListNativeAssetTypesByAuction(ctx, &auctionID)
}
