package url

import (
	"context"
	"errors"
	"sync"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

var (
	mu    sync.Mutex
	steps []func(context.Context, *Auction) error
)

// Add appends one url pipeline step.
func Add(step func(context.Context, *Auction) error) {
	if step == nil {
		return
	}

	mu.Lock()
	steps = append(steps, step)
	mu.Unlock()
}

// Reset drops the url pipeline steps.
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

// Run walks the url pipeline and returns its bid response.
func Run(ctx context.Context, auction domain.Auction, bidRequest *openrtb2.BidRequest) (*openrtb2.BidResponse, error) {
	urlAuction := &Auction{
		BidRequest:   bidRequest,
		Auction:      auction,
		CampaignBits: append([]uint32(nil), auction.CampaignBits...),
	}

	tr := trace.From(ctx)
	if tr == nil {
		for _, step := range list() {
			if err := step(ctx, urlAuction); err != nil {
				if errors.Is(err, domain.ErrNoBid) {
					return nil, nil
				}
				return nil, err
			}
		}
		return urlAuction.BidResponse, nil
	}

	for _, step := range list() {
		before := len(urlAuction.CampaignBits)
		targetIn := trace.Contains(urlAuction.CampaignBits, tr.TargetBitID)
		tr.ClearReason()

		err := step(ctx, urlAuction)
		stopped := errors.Is(err, domain.ErrNoBid)
		if err != nil && !stopped {
			return nil, err
		}

		after := len(urlAuction.CampaignBits)
		targetOut := trace.Contains(urlAuction.CampaignBits, tr.TargetBitID)
		if stopped {
			after = 0
			targetOut = false
		}
		dropped := before - after
		if dropped < 0 {
			dropped = 0
		}
		code, title := trace.StepMeta(step)
		tr.Record(trace.Step{
			Code:           code,
			Title:          title,
			BeforeCount:    before,
			AfterCount:     after,
			DroppedCount:   dropped,
			TargetIn:       targetIn,
			TargetOut:      targetOut,
			TargetDropped:  targetIn && !targetOut,
			StoppedAuction: stopped,
			Reason:         tr.TakeReason(),
		})
		if stopped {
			return nil, nil
		}
	}

	return urlAuction.BidResponse, nil
}
