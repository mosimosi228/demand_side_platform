package domain

import "testing"

func TestRejectCampaignBid(t *testing.T) {
	for _, price := range []float64{0, -1, 0.0005, 0.0009, 0.10001, 0.10005} {
		if err := RejectCampaignBid(price, 0); err == nil {
			t.Fatalf("price %v", price)
		}
	}
	for _, price := range []float64{0.001, 0.0011, 0.05, 0.1, 0.1001, 0.2, 1, 1.5, 20} {
		if err := RejectCampaignBid(price, 0); err != nil {
			t.Fatalf("price %v: %v", price, err)
		}
	}
	if err := RejectCampaignBid(0.001, 0.0005); err != nil {
		t.Fatal(err)
	}
	if err := RejectCampaignBid(1.5, 2); err == nil {
		t.Fatal("below floor")
	}
	if err := RejectCampaignBid(2, 2); err != nil {
		t.Fatal(err)
	}
}
