package url

import (
	"context"

	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist keeps campaigns that match every whitelist type.
func Whitelist(_ context.Context, urlAuction *Auction) error {
	traffic := bidrequest.TrafficOf(urlAuction.BidRequest)
	urlAuction.CampaignBits = campaignlist.Allow(urlAuction.CampaignBits, traffic, urlAuction.SourceID)

	return nil
}

// Blacklist drops campaigns that hit a blacklist value.
func Blacklist(_ context.Context, urlAuction *Auction) error {
	traffic := bidrequest.TrafficOf(urlAuction.BidRequest)
	urlAuction.CampaignBits = campaignlist.Deny(urlAuction.CampaignBits, traffic, urlAuction.SourceID)

	return nil
}
