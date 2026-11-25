package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные native-кампании, подходящие аукциону, bcat и лимиту.
func FilterCampaigns(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(nativeAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(nativeAuction.CampaignBits))

	for _, bitID := range nativeAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !bid.PassCampaign(tr, bitID, c, ok, nativeAuction.Auction, nativeAuction.BidRequest) {
			continue
		}
		keptBits = append(keptBits, bitID)
		kept = append(kept, c)
	}

	nativeAuction.CampaignBits = keptBits
	nativeAuction.Campaigns = kept
	return nil
}
