package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает кандидата среди тех, у кого Take прошёл. На фиксе шансы равные, иначе вес — CPM.
func Draw(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	if len(nativeAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	camps := make([]domain.Campaign, len(nativeAuction.Candidates))
	for i, item := range nativeAuction.Candidates {
		camps[i] = item.Campaign
	}
	idx, bidID := bid.PickFundedCampaign(tr, nativeAuction.Auction, camps)
	if idx < 0 {
		return domain.ErrNoBid
	}
	winner := nativeAuction.Candidates[idx]
	nativeAuction.Candidates = []Candidate{winner}
	nativeAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	nativeAuction.BidID = bidID
	return nil
}
