package bid

import (
	"testing"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestMinFloorUsesHigherOfAuctionAndImp(t *testing.T) {
	a := domain.Auction{Floor: 0.5}
	if got := MinFloor(a, openrtb2.Imp{BidFloor: 0.4}); got != 0.5 {
		t.Fatalf("got %v", got)
	}
	if got := MinFloor(a, openrtb2.Imp{BidFloor: 0.9}); got != 0.9 {
		t.Fatalf("got %v", got)
	}
}

func TestGateFloorRaisesCampaignMinimum(t *testing.T) {
	a := domain.Auction{Floor: 0}
	if got := GateFloor(a, openrtb2.Imp{}); got != domain.MinCampaignCPM {
		t.Fatalf("zero floor %v", got)
	}
	a.Floor = 2
	if got := GateFloor(a, openrtb2.Imp{BidFloor: 0.5}); got != 2 {
		t.Fatalf("auction floor %v", got)
	}
}

func TestBidPriceOfFixedAndOpen(t *testing.T) {
	if got := BidPriceOf(domain.Auction{Floor: 0.4, FixedPrice: true}, 2.5); got != 0.4 {
		t.Fatalf("fixed price: %v", got)
	}
	if got := BidPriceOf(domain.Auction{Floor: 0.4, FixedPrice: false}, 2.5); got != 2.5 {
		t.Fatalf("open price: %v", got)
	}
	if got := BidPriceOf(domain.Auction{}, 0); got != 0 {
		t.Fatalf("zero cpm: %v", got)
	}
}

func TestCPMShares(t *testing.T) {
	got := CPMShares([]float64{1, 3})
	if len(got) != 2 || got[0] != 0.25 || got[1] != 0.75 {
		t.Fatalf("1:3 shares %#v", got)
	}
	eq := CPMShares([]float64{0, 0})
	if len(eq) != 2 || eq[0] != 0.5 || eq[1] != 0.5 {
		t.Fatalf("zero cpm equal %#v", eq)
	}
	if got := PickWeightedCPM([]float64{4}); got != 0 {
		t.Fatalf("single: %d", got)
	}
	if got := PickWeightedCPM([]float64{0, 0, 0}); got < 0 || got > 2 {
		t.Fatalf("all zero: %d", got)
	}
}

func TestPickCreativeIndexCTR(t *testing.T) {
	if got := PickCreativeIndex(domain.RotationCTR, nil, []float64{0.01}); got != 0 {
		t.Fatalf("single %d", got)
	}
	for i := 0; i < 20; i++ {
		if got := PickCreativeIndex(domain.RotationCTR, nil, []float64{0, 0.5, 0}); got != 1 {
			t.Fatalf("only positive: %d", got)
		}
	}
	if got := PickCreativeIndex(domain.RotationCTR, nil, []float64{0, -1}); got != 0 && got != 1 {
		t.Fatalf("none positive: %d", got)
	}
	high := 0
	for i := 0; i < 1000; i++ {
		if PickCreativeIndex(domain.RotationCTR, nil, []float64{0.9, 0.1}) == 0 {
			high++
		}
	}
	if high < 700 {
		t.Fatalf("share %d", high)
	}
}

func TestCPMOK(t *testing.T) {
	if !CPMOK(0.5, 0.5) || CPMOK(0.49, 0.5) {
		t.Fatal("floor boundary")
	}
}
