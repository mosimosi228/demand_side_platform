package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные video-кампании, подходящие аукциону, bcat и лимиту.
func FilterCampaigns(ctx context.Context, videoAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(videoAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(videoAuction.CampaignBits))

	for _, bitID := range videoAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !bid.PassCampaign(tr, bitID, c, ok, videoAuction.Auction, videoAuction.BidRequest) {
			continue
		}
		keptBits = append(keptBits, bitID)
		kept = append(kept, c)
	}

	videoAuction.CampaignBits = keptBits
	videoAuction.Campaigns = kept
	return nil
}
