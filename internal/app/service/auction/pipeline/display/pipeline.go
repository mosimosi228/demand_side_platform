package display

import (
	"context"
	"errors"
	"sync"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

var (
	mu    sync.Mutex
	steps []func(context.Context, *Auction) error
)

// Add appends one display pipeline step.
func Add(step func(context.Context, *Auction) error) {
	if step == nil {
		return
	}

	mu.Lock()
	steps = append(steps, step)
	mu.Unlock()
}

// Reset drops the display pipeline steps.
func Reset() {
	mu.Lock()
	steps = nil
	mu.Unlock()
}

func list() []func(context.Context, *Auction) error {
	mu.Lock()
	pipeline := append([]func(context.Context, *Auction) error(nil), steps...)
	mu.Unlock()

	return pipeline
}

// Run walks the display pipeline and returns its bid response.
func Run(ctx context.Context, auction domain.Auction, bidRequest *openrtb2.BidRequest) (*openrtb2.BidResponse, error) {
	displayAuction := &Auction{
		BidRequest:   bidRequest,
		Auction:      auction,
		CampaignBits: append([]uint32(nil), auction.CampaignBits...),
	}

	for _, step := range list() {
		if err := step(ctx, displayAuction); err != nil {
			if errors.Is(err, domain.ErrNoBid) {
				return nil, nil
			}

			return nil, err
		}
	}

	return displayAuction.BidResponse, nil
}
