package video

import (
	"context"

	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist keeps campaigns that match every whitelist type.
func Whitelist(_ context.Context, videoAuction *Auction) error {
	traffic := bidrequest.TrafficOf(videoAuction.BidRequest)
	videoAuction.CampaignBits = campaignlist.Allow(videoAuction.CampaignBits, traffic, videoAuction.SourceID)

	return nil
}

// Blacklist drops campaigns that hit a blacklist value.
func Blacklist(_ context.Context, videoAuction *Auction) error {
	traffic := bidrequest.TrafficOf(videoAuction.BidRequest)
	videoAuction.CampaignBits = campaignlist.Deny(videoAuction.CampaignBits, traffic, videoAuction.SourceID)

	return nil
}
