package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist keeps campaigns that match every whitelist type.
func Whitelist(ctx context.Context, videoAuction *Auction) error {
	traffic := bidrequest.TrafficOf(videoAuction.BidRequest)
	tr := trace.From(ctx)
	before := videoAuction.CampaignBits
	videoAuction.CampaignBits = campaignlist.Allow(before, traffic, videoAuction.Source)
	if tr != nil {
		tr.DropMissing(before, videoAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainAllow(bitID, traffic, videoAuction.Source)
		})
	}
	return nil
}

// Blacklist drops campaigns that hit a blacklist value.
func Blacklist(ctx context.Context, videoAuction *Auction) error {
	traffic := bidrequest.TrafficOf(videoAuction.BidRequest)
	tr := trace.From(ctx)
	before := videoAuction.CampaignBits
	videoAuction.CampaignBits = campaignlist.Deny(before, traffic, videoAuction.Source)
	if tr != nil {
		tr.DropMissing(before, videoAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainDeny(bitID, traffic, videoAuction.Source)
		})
	}
	return nil
}
