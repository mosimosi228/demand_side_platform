package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает одного кандидата с вероятностью, пропорциональной CPM.
func Draw(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	if len(nativeAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	cpms := make([]float64, len(nativeAuction.Candidates))
	bits := make([]uint32, len(nativeAuction.Candidates))
	for i, item := range nativeAuction.Candidates {
		cpms[i] = item.Campaign.CPM
		bits[i] = item.Campaign.BitID
	}
	idx := bid.PickWeightedCPM(cpms)
	if tr != nil {
		bid.RecordDraw(tr, bits, bid.CPMShares(cpms), idx)
	}
	winner := nativeAuction.Candidates[idx]
	nativeAuction.Candidates = []Candidate{winner}
	nativeAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	return nil
}
