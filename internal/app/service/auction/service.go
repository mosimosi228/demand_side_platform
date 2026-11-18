package auction

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/service/auction/load"
	"ad-network/demand/internal/app/service/auction/pipeline/display"
	"ad-network/demand/internal/app/service/auction/pipeline/native"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/auction/pipeline/video"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Run reads the auction from cache, requires it to be active, then runs that format.
// A nil response is no bid.
func Run(ctx context.Context, id uuid.UUID, bidRequest *openrtb2.BidRequest) (*openrtb2.BidResponse, error) {
	if bidRequest == nil || len(bidRequest.Imp) == 0 {
		return nil, fmt.Errorf("%w: imp", domain.ErrValidation)
	}

	auction, err := cache.Auction(id, func() (domain.Auction, error) {
		return load.Auction(ctx, id)
	})

	if err != nil {
		return nil, err
	}

	if auction.Status != domain.StatusActive {
		return nil, nil
	}

	switch auction.Format {
	case domain.FormatURL:
		return url.Run(ctx, auction, bidRequest)
	case domain.FormatVideo:
		if bidRequest.Imp[0].Video == nil {
			return nil, nil
		}

		return video.Run(ctx, auction, bidRequest)
	case domain.FormatNative:
		if bidRequest.Imp[0].Native == nil {
			return nil, nil
		}

		return native.Run(ctx, auction, bidRequest)
	case domain.FormatDisplay:
		if bidRequest.Imp[0].Banner == nil {
			return nil, nil
		}

		return display.Run(ctx, auction, bidRequest)
	default:
		return nil, nil
	}
}
