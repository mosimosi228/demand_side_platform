package auction

import (
	"context"
	"testing"

	"ad-network/demand/internal/app/service/auction/trace"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestRunNoCountryIsNoBid(t *testing.T) {
	req := &openrtb2.BidRequest{
		ID:   "req",
		Imp:  []openrtb2.Imp{{ID: "imp"}},
		Site: &openrtb2.Site{ID: "site"},
	}
	resp, err := Run(context.Background(), uuid.New(), req)
	if err != nil || resp != nil {
		t.Fatalf("live no-country resp=%v err=%v", resp, err)
	}

	tr := trace.New(0, uuid.Nil)
	resp, err = Run(trace.With(context.Background(), tr), uuid.New(), req)
	if err != nil || resp != nil {
		t.Fatalf("traced no-country resp=%v err=%v", resp, err)
	}
	if len(tr.Steps) != 1 || tr.Steps[0].Code != "country" || !tr.Steps[0].StoppedAuction {
		t.Fatalf("steps %+v", tr.Steps)
	}
}
