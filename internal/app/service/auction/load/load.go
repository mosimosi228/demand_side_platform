package load

import (
	"context"
	"fmt"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
)

// Auction reads one auction and the campaign bits linked to it.
func Auction(ctx context.Context, id uuid.UUID) (domain.Auction, error) {
	if db.Q == nil {
		return domain.Auction{}, fmt.Errorf("%w: auction", domain.ErrNotFound)
	}

	auction, err := db.Q.GetAuction(ctx, id)

	if err != nil || auction == nil {
		return domain.Auction{}, fmt.Errorf("%w: auction", domain.ErrNotFound)
	}

	campaignAuctions, err := db.Q.ListCampaignAuctionsByAuction(ctx, id)

	if err != nil {
		return domain.Auction{}, err
	}

	campaignBits := make([]uint32, 0, len(campaignAuctions))

	for _, campaignAuction := range campaignAuctions {
		campaign, err := db.Q.GetCampaign(ctx, campaignAuction.CampaignID)

		if err != nil || campaign == nil || campaign.BitID < 0 {
			continue
		}

		campaignBits = append(campaignBits, uint32(campaign.BitID))
	}

	return domain.Auction{
		ID:           auction.ID,
		Format:       formatOf(auction.Format),
		Kind:         kindOf(auction.Type),
		Status:       statusOf(auction.Status),
		Floor:        auction.FloorPrice,
		FixedPrice:   auction.IsFixedPrice,
		Payment:      paymentOf(auction.PaymentModel),
		RateWindow:   auction.RateWindow,
		RateLimit:    auction.RateLimit,
		Categories:   categoriesOf(auction.Categories),
		CampaignBits: campaignBits,
	}, nil
}
