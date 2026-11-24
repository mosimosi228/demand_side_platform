package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCampaigns оставляет активные display-кампании, подходящие аукциону и bcat.
func FilterCampaigns(ctx context.Context, displayAuction *Auction) error {
	tr := trace.From(ctx)
	keptBits := make([]uint32, 0, len(displayAuction.CampaignBits))
	kept := make([]domain.Campaign, 0, len(displayAuction.CampaignBits))

	for _, bitID := range displayAuction.CampaignBits {
		c, ok := campaignstore.Get(bitID)
		if !ok || !bid.CampaignOK(c, displayAuction.Auction, displayAuction.BidRequest) {
			if tr != nil {
				reason := bid.ExplainCampaign(c, ok, displayAuction.Auction, displayAuction.BidRequest)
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

	displayAuction.CampaignBits = keptBits
	displayAuction.Campaigns = kept
	return nil
}
