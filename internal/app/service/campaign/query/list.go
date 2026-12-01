package query

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Filter сужает страницу кампаний. Nil OwnerID не фильтрует по владельцу.
type Filter struct {
	Title     string
	Status    string
	Format    string
	OwnerID   *uuid.UUID
	AuctionID *uuid.UUID
	SortDir   string
}

// List возвращает одну страницу кампаний и общее число.
func List(ctx context.Context, limit, offset int, filter Filter) ([]*mapping.Campaign, int64, error) {
	total, err := db.Q.CountCampaigns(ctx, mapping.CountCampaignsParams{
		OwnerID:   filter.OwnerID,
		Title:     filter.Title,
		Status:    filter.Status,
		Format:    filter.Format,
		AuctionID: filter.AuctionID,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListCampaigns(ctx, mapping.ListCampaignsParams{
		OwnerID:   filter.OwnerID,
		Title:     filter.Title,
		Status:    filter.Status,
		Format:    filter.Format,
		AuctionID: filter.AuctionID,
		SortDir:   filter.SortDir,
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
