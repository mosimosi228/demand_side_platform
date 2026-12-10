package bidrule

import (
	"context"
	"errors"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
)

// LinkedFloor — самый высокий floor аукционов, к которым кампания уже привязана.
// Привязок нет — 0. Пропавший аукцион в порог не входит.
func LinkedFloor(ctx context.Context, campaignID uuid.UUID) (float64, error) {
	if db.Q == nil || campaignID == uuid.Nil {
		return 0, nil
	}
	links, err := db.Q.ListCampaignAuctionsByCampaign(ctx, campaignID)
	if err != nil {
		return 0, err
	}
	max := 0.0
	for _, link := range links {
		if link == nil {
			continue
		}
		auction, err := db.Q.GetAuction(ctx, link.AuctionID)
		if err != nil {
			if errors.Is(db.MapRead(err), domain.ErrNotFound) {
				continue
			}
			return 0, err
		}
		if auction != nil && auction.FloorPrice > max {
			max = auction.FloorPrice
		}
	}
	return max, nil
}

// Cover проверяет цены против самого высокого floor уже привязанных аукционов.
func Cover(ctx context.Context, campaignID uuid.UUID, prices ...float64) error {
	floor, err := LinkedFloor(ctx, campaignID)
	if err != nil {
		return err
	}
	for _, price := range prices {
		if err := domain.RejectCampaignBid(price, floor); err != nil {
			return err
		}
	}
	return nil
}
