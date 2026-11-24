package auctionuser

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List возвращает одну страницу пользователей аукциона.
func List(ctx context.Context, auctionID uuid.UUID, limit, offset int) ([]*mapping.AuctionUser, int64, error) {
	total, err := db.Q.CountAuctionUsers(ctx, auctionID)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListAuctionUsers(ctx, mapping.ListAuctionUsersParams{
		AuctionID: auctionID,
		RowLimit:  int32(limit),
		RowOffset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	if total > math.MaxInt64 {
		return rows, math.MaxInt64, nil
	}
	return rows, int64(total), nil
}
