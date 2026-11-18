package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

// FilterRequestTargets fills native facts and keeps campaigns that match the live filter.
func FilterRequestTargets(_ context.Context, nativeAuction *Auction) error {
	nativeAuction.Facts = domain.NativeBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(nativeAuction.BidRequest)}}
	targetFilter := filter.CampaignTargetFilter()

	if targetFilter == nil {
		nativeAuction.CampaignBits = nil
		return nil
	}

	nativeAuction.CampaignBits = campaignbits.Keep(nativeAuction.CampaignBits, targetFilter.MatchNative(nativeAuction.Facts))

	return nil
}
