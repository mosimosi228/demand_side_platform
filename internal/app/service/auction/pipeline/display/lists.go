package display

import (
	"context"

	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist keeps campaigns that match every whitelist type.
func Whitelist(_ context.Context, displayAuction *Auction) error {
	traffic := bidrequest.TrafficOf(displayAuction.BidRequest)
	displayAuction.CampaignBits = campaignlist.Allow(displayAuction.CampaignBits, traffic, displayAuction.SourceID)

	return nil
}

// Blacklist drops campaigns that hit a blacklist value.
func Blacklist(_ context.Context, displayAuction *Auction) error {
	traffic := bidrequest.TrafficOf(displayAuction.BidRequest)
	displayAuction.CampaignBits = campaignlist.Deny(displayAuction.CampaignBits, traffic, displayAuction.SourceID)

	return nil
}
