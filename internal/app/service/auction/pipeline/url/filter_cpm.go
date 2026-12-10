package url

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCPM снимает кампании, у которых CPM ниже minFloor.
// На фиксированной цене bidfloor запроса выше floor аукциона снимает аукцион целиком.
func FilterCPM(ctx context.Context, urlAuction *Auction) error {
	tr := trace.From(ctx)
	if bid.StopRequestAboveFixed(tr, urlAuction.Auction, urlAuction.BidRequest.Imp[0]) {
		urlAuction.Candidates = nil
		urlAuction.CampaignBits = nil
		return domain.ErrNoBid
	}
	if len(urlAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	minFloor := bid.GateFloor(urlAuction.Auction, urlAuction.BidRequest.Imp[0])
	kept := make([]Candidate, 0, len(urlAuction.Candidates))
	for _, item := range urlAuction.Candidates {
		item.Campaign = bid.StampRequestPrice(tr, urlAuction.Auction, item.Campaign, urlAuction.BidRequest)
		if bid.DropBelowFloor(tr, item.Campaign.BitID, item.Campaign.CPM, minFloor) {
			continue
		}
		kept = append(kept, item)
	}
	if len(kept) == 0 {
		if tr != nil {
			tr.SetReason(fmt.Sprintf("Ни одна кампания не набрала минимальную ставку %.3f$", minFloor))
		}
		urlAuction.Candidates = nil
		urlAuction.CampaignBits = nil
		return domain.ErrNoBid
	}

	bits := make([]uint32, len(kept))
	for i, item := range kept {
		bits[i] = item.Campaign.BitID
	}
	urlAuction.Candidates = kept
	urlAuction.CampaignBits = bits
	if tr != nil {
		tr.SetPassed(bits)
		if trace.Contains(bits, tr.TargetBitID) {
			tr.TargetPassed = true
		}
	}
	return nil
}
