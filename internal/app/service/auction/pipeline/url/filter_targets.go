package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

// FilterRequestTargets fills url facts and keeps campaigns that match the live filter.
func FilterRequestTargets(_ context.Context, urlAuction *Auction) error {
	urlAuction.Facts = domain.URLBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(urlAuction.BidRequest)}}
	targetFilter := filter.CampaignTargetFilter()

	if targetFilter == nil {
		urlAuction.CampaignBits = nil
		return nil
	}

	urlAuction.CampaignBits = campaignbits.Keep(urlAuction.CampaignBits, targetFilter.MatchURL(urlAuction.Facts))

	return nil
}
