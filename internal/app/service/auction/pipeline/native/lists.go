package native

import (
	"context"

	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist keeps campaigns that match every whitelist type.
func Whitelist(_ context.Context, nativeAuction *Auction) error {
	traffic := bidrequest.TrafficOf(nativeAuction.BidRequest)
	nativeAuction.CampaignBits = campaignlist.Allow(nativeAuction.CampaignBits, traffic, nativeAuction.SourceID)

	return nil
}

// Blacklist drops campaigns that hit a blacklist value.
func Blacklist(_ context.Context, nativeAuction *Auction) error {
	traffic := bidrequest.TrafficOf(nativeAuction.BidRequest)
	nativeAuction.CampaignBits = campaignlist.Deny(nativeAuction.CampaignBits, traffic, nativeAuction.SourceID)

	return nil
}
