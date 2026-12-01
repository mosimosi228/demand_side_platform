package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает кандидата среди тех, у кого Take прошёл. На фиксе шансы равные, иначе вес — CPM.
func Draw(ctx context.Context, videoAuction *Auction) error {
	tr := trace.From(ctx)
	if len(videoAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	camps := make([]domain.Campaign, len(videoAuction.Candidates))
	for i, item := range videoAuction.Candidates {
		camps[i] = item.Campaign
	}
	idx, bidID := bid.PickFundedCampaign(tr, videoAuction.Auction, camps)
	if idx < 0 {
		return domain.ErrNoBid
	}
	winner := videoAuction.Candidates[idx]
	videoAuction.Candidates = []Candidate{winner}
	videoAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	videoAuction.BidID = bidID
	return nil
}
