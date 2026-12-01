package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает кандидата среди тех, у кого Take прошёл. На фиксе шансы равные, иначе вес — CPM.
func Draw(ctx context.Context, displayAuction *Auction) error {
	tr := trace.From(ctx)
	if len(displayAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	camps := make([]domain.Campaign, len(displayAuction.Candidates))
	for i, item := range displayAuction.Candidates {
		camps[i] = item.Campaign
	}
	idx, bidID := bid.PickFundedCampaign(tr, displayAuction.Auction, camps)
	if idx < 0 {
		return domain.ErrNoBid
	}
	winner := displayAuction.Candidates[idx]
	displayAuction.Candidates = []Candidate{winner}
	displayAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	displayAuction.BidID = bidID
	return nil
}
