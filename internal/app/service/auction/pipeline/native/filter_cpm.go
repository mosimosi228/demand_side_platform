package native

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCPM снимает кампании, у которых CPM ниже minFloor.
// На фиксированной цене bidfloor запроса выше floor аукциона снимает аукцион целиком.
func FilterCPM(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	if bid.StopRequestAboveFixed(tr, nativeAuction.Auction, nativeAuction.BidRequest.Imp[0]) {
		nativeAuction.Candidates = nil
		nativeAuction.CampaignBits = nil
		return domain.ErrNoBid
	}
	if len(nativeAuction.Candidates) == 0 {
		if tr != nil {
			tr.SetReason("После фильтрации не осталось ни одной подходящей кампании")
		}
		return domain.ErrNoBid
	}

	minFloor := bid.GateFloor(nativeAuction.Auction, nativeAuction.BidRequest.Imp[0])
	kept := make([]Candidate, 0, len(nativeAuction.Candidates))
	for _, item := range nativeAuction.Candidates {
		item.Campaign = bid.StampRequestPrice(tr, nativeAuction.Auction, item.Campaign, nativeAuction.BidRequest)
		if bid.DropBelowFloor(tr, item.Campaign.BitID, item.Campaign.CPM, minFloor) {
			continue
		}
		kept = append(kept, item)
	}
	if len(kept) == 0 {
		if tr != nil {
			tr.SetReason(fmt.Sprintf("Ни одна кампания не набрала минимальную ставку %.3f$", minFloor))
		}
		nativeAuction.Candidates = nil
		nativeAuction.CampaignBits = nil
		return domain.ErrNoBid
	}

	bits := make([]uint32, len(kept))
	for i, item := range kept {
		bits[i] = item.Campaign.BitID
	}
	nativeAuction.Candidates = kept
	nativeAuction.CampaignBits = bits
	if tr != nil {
		tr.SetPassed(bits)
		if trace.Contains(bits, tr.TargetBitID) {
			tr.TargetPassed = true
		}
	}
	return nil
}
