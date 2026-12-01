package query

import (
	"context"
	"math"

	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Filter сужает страницу аукционов. Пустые поля не фильтруют.
type Filter struct {
	Title    string
	Status   string
	Format   string
	DealType string
	SeeAll   bool
	ViewerID uuid.UUID
	SortDir  string
}

// List возвращает одну страницу аукционов, видимых вызывающему, и общее число.
func List(ctx context.Context, limit, offset int, filter Filter) ([]*mapping.Auction, int64, error) {
	total, err := db.Q.CountAuctions(ctx, mapping.CountAuctionsParams{
		Title:    filter.Title,
		Status:   filter.Status,
		Format:   filter.Format,
		DealType: filter.DealType,
		SeeAll:   filter.SeeAll,
		ViewerID: filter.ViewerID,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListAuctions(ctx, mapping.ListAuctionsParams{
		Title:     filter.Title,
		Status:    filter.Status,
		Format:    filter.Format,
		DealType:  filter.DealType,
		SeeAll:    filter.SeeAll,
		ViewerID:  filter.ViewerID,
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

// ListAttachable возвращает аукционы, уже связанные с кампанией, плюс те, которые владелец кампании может привязать.
func ListAttachable(ctx context.Context, limit, offset int, campaign *mapping.Campaign) ([]*mapping.Auction, int64, error) {
	params := mapping.ListAttachableAuctionsParams{
		CampaignID:   campaign.ID,
		Format:       campaign.Format,
		PaymentModel: campaign.PaymentModel,
		OwnerID:      campaign.OwnerID,
		RowLimit:     int32(limit),
		RowOffset:    int32(offset),
	}
	total, err := db.Q.CountAttachableAuctions(ctx, mapping.CountAttachableAuctionsParams{
		CampaignID:   params.CampaignID,
		Format:       params.Format,
		PaymentModel: params.PaymentModel,
		OwnerID:      params.OwnerID,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Q.ListAttachableAuctions(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	if total > math.MaxInt64 {
		return rows, math.MaxInt64, nil
	}
	return rows, int64(total), nil
}
