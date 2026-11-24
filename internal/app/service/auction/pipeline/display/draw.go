package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// Draw выбирает одного кандидата с вероятностью, пропорциональной CPM.
func Draw(ctx context.Context, displayAuction *Auction) error {
	tr := trace.From(ctx)
	if len(displayAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	cpms := make([]float64, len(displayAuction.Candidates))
	bits := make([]uint32, len(displayAuction.Candidates))
	for i, item := range displayAuction.Candidates {
		cpms[i] = item.Campaign.CPM
		bits[i] = item.Campaign.BitID
	}
	idx := bid.PickWeightedCPM(cpms)
	if tr != nil {
		bid.RecordDraw(tr, bits, bid.CPMShares(cpms), idx)
	}
	winner := displayAuction.Candidates[idx]
	displayAuction.Candidates = []Candidate{winner}
	displayAuction.CampaignBits = []uint32{winner.Campaign.BitID}
	return nil
}
