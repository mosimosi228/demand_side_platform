package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// BuildBid собирает BidResponse для кампании, которую оставил Draw.
func BuildBid(ctx context.Context, displayAuction *Auction) error {
	tr := trace.From(ctx)
	if len(displayAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	winner := displayAuction.Candidates[0]
	weights := make([]int32, len(winner.Creatives))
	ctrs := make([]float64, len(winner.Creatives))
	for i, cr := range winner.Creatives {
		weights[i] = cr.Weight
		ctrs[i] = cr.CTR
	}
	creative := winner.Creatives[bid.PickCreativeIndex(winner.Campaign.Rotation, weights, ctrs)]
	price := bid.BidPriceOf(displayAuction.Auction, winner.Campaign.CPM)

	displayAuction.BidResponse = bid.BuildDisplayResponse(displayAuction.BidRequest, winner.Campaign, creative, price, displayAuction.BidID, tr != nil)
	displayAuction.CampaignBits = []uint32{winner.Campaign.BitID}

	if tr != nil {
		tr.SetWinner(winner.Campaign.ID, creative.ID)
	}

	return nil
}
