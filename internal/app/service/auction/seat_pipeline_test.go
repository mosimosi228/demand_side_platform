package auction

import (
	"context"
	"testing"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/pipeline/display"
	"ad-network/demand/internal/app/service/auction/pipeline/native"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/auction/pipeline/video"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestWSeatDropsBeforeCreatives(t *testing.T) {
	t.Cleanup(restoreAllPipelines)

	cases := []struct {
		name   string
		format domain.Format
		imp    openrtb2.Imp
		run    func(context.Context, domain.Auction, *openrtb2.BidRequest) (*openrtb2.BidResponse, error)
		wire   func()
	}{
		{
			name: "display", format: domain.FormatDisplay,
			imp: openrtb2.Imp{ID: "i", Banner: &openrtb2.Banner{}},
			run: display.Run,
			wire: func() {
				display.Reset()
				display.Add(display.FilterCampaigns)
				display.Add(display.CheckWSeat)
				display.Add(display.FilterCreatives)
			},
		},
		{
			name: "video", format: domain.FormatVideo,
			imp: openrtb2.Imp{ID: "i", Video: &openrtb2.Video{}},
			run: video.Run,
			wire: func() {
				video.Reset()
				video.Add(video.FilterCampaigns)
				video.Add(video.CheckWSeat)
				video.Add(video.FilterCreatives)
			},
		},
		{
			name: "native", format: domain.FormatNative,
			imp: openrtb2.Imp{ID: "i", Native: &openrtb2.Native{}},
			run: native.Run,
			wire: func() {
				native.Reset()
				native.Add(native.FilterCampaigns)
				native.Add(native.CheckWSeat)
				native.Add(native.FilterCreatives)
			},
		},
		{
			name: "url", format: domain.FormatURL,
			imp: openrtb2.Imp{ID: "i"},
			run: url.Run,
			wire: func() {
				url.Reset()
				url.Add(url.FilterCampaigns)
				url.Add(url.CheckWSeat)
				url.Add(url.FilterCreatives)
			},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			owner := uuid.New()
			campaignID := uuid.New()
			campaignstore.Replace(map[uint32]domain.Campaign{
				1: {
					BitID: 1, ID: campaignID, OwnerID: owner,
					Format: test.format, Status: domain.StatusActive, Payment: domain.PaymentPerShow,
				},
			})
			test.wire()
			tr := trace.New(1, campaignID)
			_, err := test.run(trace.With(context.Background(), tr), domain.Auction{
				Format: test.format, Status: domain.StatusActive, Payment: domain.PaymentPerShow,
				CampaignBits: []uint32{1},
			}, &openrtb2.BidRequest{
				ID:    "req",
				Imp:   []openrtb2.Imp{test.imp},
				WSeat: []string{uuid.NewString()},
			})
			if err != nil {
				t.Fatal(err)
			}
			var wseat, creatives *trace.Step
			for i := range tr.Steps {
				step := &tr.Steps[i]
				switch step.Code {
				case "check_wseat":
					wseat = step
				case "filter_creatives":
					creatives = step
				}
			}
			if wseat == nil || wseat.DroppedCount != 1 || wseat.AfterCount != 0 {
				t.Fatalf("wseat %#v", wseat)
			}
			if creatives == nil || creatives.BeforeCount != 0 {
				t.Fatalf("creatives %#v", creatives)
			}
		})
	}
}
