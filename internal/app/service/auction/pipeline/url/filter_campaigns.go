package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные url-кампании, подходящие аукциону и bcat.
func FilterCampaigns(ctx context.Context, urlAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(urlAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(urlAuction.CampaignBits))

	for _, bitID := range urlAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !ok || !bid.CampaignOK(c, urlAuction.Auction, urlAuction.BidRequest) {
			if tr != nil {
				reason := bid.ExplainCampaign(c, ok, urlAuction.Auction, urlAuction.BidRequest)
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

	urlAuction.CampaignBits = keptBits
	urlAuction.Campaigns = kept
	return nil
}
