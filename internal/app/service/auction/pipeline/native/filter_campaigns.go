package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные native-кампании, подходящие аукциону и bcat.
func FilterCampaigns(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(nativeAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(nativeAuction.CampaignBits))

	for _, bitID := range nativeAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !ok || !bid.CampaignOK(c, nativeAuction.Auction, nativeAuction.BidRequest) {
			if tr != nil {
				reason := bid.ExplainCampaign(c, ok, nativeAuction.Auction, nativeAuction.BidRequest)
				tr.Drop(bitID, reason)
				if bitID == tr.TargetBitID {
					tr.SetReason(reason)
				}
			}
			continue
		}
		keptBits = append(keptBits, bitID)
		kept = append(kept, c)
	}

	nativeAuction.CampaignBits = keptBits
	nativeAuction.Campaigns = kept
	return nil
}
