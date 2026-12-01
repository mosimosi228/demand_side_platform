package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// BuildBid собирает VAST BidResponse для кампании, которую оставил Draw.
func BuildBid(ctx context.Context, videoAuction *Auction) error {
	tr := trace.From(ctx)
	if len(videoAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	winner := videoAuction.Candidates[0]
	weights := make([]int32, len(winner.Creatives))
	ctrs := make([]float64, len(winner.Creatives))
	for i, cr := range winner.Creatives {
		weights[i] = cr.Weight
		ctrs[i] = cr.CTR
	}
	creative := winner.Creatives[bid.PickCreativeIndex(winner.Campaign.Rotation, weights, ctrs)]
	price := bid.BidPriceOf(videoAuction.Auction, winner.Campaign.CPM)

	videoAuction.BidResponse = bid.BuildVideoResponse(videoAuction.BidRequest, winner.Campaign, creative, price, videoAuction.BidID, tr != nil)
	videoAuction.CampaignBits = []uint32{winner.Campaign.BitID}

	if tr != nil {
		tr.SetWinner(winner.Campaign.ID, creative.ID)
	}

	return nil
}
