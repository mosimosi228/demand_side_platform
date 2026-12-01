package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает кандидата среди тех, у кого Take прошёл. На фиксе шансы равные, иначе вес — CPM.
func Draw(ctx context.Context, urlAuction *Auction) error {
	tr := trace.From(ctx)
	if len(urlAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	camps := make([]domain.Campaign, len(urlAuction.Candidates))
	for i, item := range urlAuction.Candidates {
		camps[i] = item.Campaign
	}
	idx, bidID := bid.PickFundedCampaign(tr, urlAuction.Auction, camps)
	if idx < 0 {
		return domain.ErrNoBid
	}
	winner := urlAuction.Candidates[idx]
	urlAuction.Candidates = []Candidate{winner}
	urlAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	urlAuction.BidID = bidID
	return nil
}
