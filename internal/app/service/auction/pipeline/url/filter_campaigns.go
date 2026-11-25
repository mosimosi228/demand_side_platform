package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные url-кампании, подходящие аукциону, bcat и лимиту.
func FilterCampaigns(ctx context.Context, urlAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(urlAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(urlAuction.CampaignBits))

	for _, bitID := range urlAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !bid.PassCampaign(tr, bitID, c, ok, urlAuction.Auction, urlAuction.BidRequest) {
			continue
		}
		keptBits = append(keptBits, bitID)
		kept = append(kept, c)
	}

	urlAuction.CampaignBits = keptBits
	urlAuction.Campaigns = kept
	return nil
}
