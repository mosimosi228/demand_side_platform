package query

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
)

// Filter narrows an auction page. Empty fields do not filter.
type Filter struct {
	Title    string
	Status   string
	Format   string
	DealType string
}

// List returns one page of auctions and the total count.
func List(ctx context.Context, limit, offset int, filter Filter) ([]*mapping.Auction, int64, error) {
	total, err := db.Q.CountAuctions(ctx, mapping.CountAuctionsParams{
		Title:    filter.Title,
		Status:   filter.Status,
		Format:   filter.Format,
		DealType: filter.DealType,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListAuctions(ctx, mapping.ListAuctionsParams{
		Title:     filter.Title,
		Status:    filter.Status,
		Format:    filter.Format,
		DealType:  filter.DealType,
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
