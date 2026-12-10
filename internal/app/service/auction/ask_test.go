package auction

import (
	"context"
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestAskRejectsOtherFormat(t *testing.T) {
	cache.Init()
	id := uuid.New()
	putAuction(domain.Auction{ID: id, Format: domain.FormatDisplay, Status: domain.StatusActive})
	_, err := Ask(context.Background(), id, "video", &openrtb2.BidRequest{})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestAskSameFormatReachesRun(t *testing.T) {
	cache.Init()
	id := uuid.New()
	putAuction(domain.Auction{ID: id, Format: domain.FormatDisplay, Status: domain.StatusActive})
	_, err := Ask(context.Background(), id, "display", &openrtb2.BidRequest{})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatal(err)
	}
}
