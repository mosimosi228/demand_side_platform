package query

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
)

// List returns one page of auctions and the total count.
func List(ctx context.Context, limit, offset int) ([]*mapping.Auction, int64, error) {
	total, err := db.Q.CountAuctions(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListAuctions(ctx, mapping.ListAuctionsParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	if total > math.MaxInt64 {
		return rows, math.MaxInt64, nil
	}
	return rows, int64(total), nil
}
