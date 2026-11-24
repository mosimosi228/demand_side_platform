package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает одного кандидата с вероятностью, пропорциональной CPM.
func Draw(ctx context.Context, videoAuction *Auction) error {
	tr := trace.From(ctx)
	if len(videoAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	cpms := make([]float64, len(videoAuction.Candidates))
	bits := make([]uint32, len(videoAuction.Candidates))
	for i, item := range videoAuction.Candidates {
		cpms[i] = item.Campaign.CPM
		bits[i] = item.Campaign.BitID
	}
	idx := bid.PickWeightedCPM(cpms)
	if tr != nil {
		bid.RecordDraw(tr, bits, bid.CPMShares(cpms), idx)
	}
	winner := videoAuction.Candidates[idx]
	videoAuction.Candidates = []Candidate{winner}
	videoAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	return nil
}
