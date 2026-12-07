package auctiontest

import (
	"testing"

	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestReleaseFinanceReturnsReserve(t *testing.T) {
	prev := releaseReserve
	var ids []string
	releaseReserve = func(id string) { ids = append(ids, id) }
	t.Cleanup(func() { releaseReserve = prev })
	releaseFinance(nil)
	releaseFinance(&openrtb2.BidResponse{
		SeatBid: []openrtb2.SeatBid{{
			Bid: []openrtb2.Bid{{ID: "bid-1"}, {}},
		}},
	})
	if len(ids) != 1 || ids[0] != "bid-1" {
		t.Fatalf("%v", ids)
	}
}
