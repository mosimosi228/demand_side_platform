package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

// FilterRequestTargets fills display facts and keeps campaigns that match the live filter.
func FilterRequestTargets(_ context.Context, displayAuction *Auction) error {
	displayAuction.Facts = domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(displayAuction.BidRequest)}}
	targetFilter := filter.CampaignTargetFilter()

	if targetFilter == nil {
		displayAuction.CampaignBits = nil
		return nil
	}

	displayAuction.CampaignBits = campaignbits.Keep(displayAuction.CampaignBits, targetFilter.MatchDisplay(displayAuction.Facts))

	return nil
}
