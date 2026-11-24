package query

import (
	"context"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает типы IAB по умолчанию плюс коды одного аукциона.
func List(ctx context.Context, auctionID uuid.UUID) ([]*mapping.NativeAssetType, error) {
	if auctionID == uuid.Nil {
		return db.Q.ListDefaultNativeAssetTypes(ctx)
	}
	return db.Q.ListNativeAssetTypesByAuction(ctx, &auctionID)
}
