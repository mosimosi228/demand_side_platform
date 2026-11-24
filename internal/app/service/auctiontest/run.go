package auctiontest

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction"
	"ad-network/demand/internal/app/service/auction/trace"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Run собирает внутренний BidRequest и вызывает auction.Run с read-only трассировкой нескольких кампаний.
func Run(ctx context.Context, auctionID uuid.UUID, params Params) (Result, error) {
	built, err := BuildRequest(ctx, auctionID, params)
	if err != nil {
		return Result{}, err
	}

	collector := trace.New(0, uuid.Nil)
	start := time.Now()
	resp, err := auction.Run(trace.With(ctx, collector), auctionID, &built.Request)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return Result{}, err
	}

	out := Result{
		Auction:          built.Auction,
		AppliedParams:    orEmpty(built.Params),
		PassedCampaigns:  orEmpty(collector.Passed),
		Chances:          orEmpty(collector.Chances),
		DroppedCampaigns: orEmpty(collector.Dropped),
		Steps:            orEmpty(collector.Steps),
		DurationMs:       elapsed,
	}

	if resp != nil && collector.WinnerCampaignID != nil {
		out.Winner = winnerOf(*collector.WinnerCampaignID, collector.WinnerCreativeID, collector.Passed, resp)
	}

	return out, nil
}

func winnerOf(campaignID uuid.UUID, creativeID *uuid.UUID, passed []trace.CampaignRef, resp *openrtb2.BidResponse) *Winner {
	w := &Winner{ID: campaignID, BidResponse: resp}
	if creativeID != nil {
		w.CreativeID = *creativeID
	}
	for _, item := range passed {
		if item.CampaignID == campaignID {
			w.Title = item.Title
			w.CPM = item.CPM
			break
		}
	}
	if resp != nil && len(resp.SeatBid) > 0 && len(resp.SeatBid[0].Bid) > 0 {
		w.Price = resp.SeatBid[0].Bid[0].Price
	}
	return w
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
