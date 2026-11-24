package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist оставляет кампании, которые совпали по каждому типу вайтлиста.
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

// Blacklist снимает кампании, которые попали в значение блеклиста.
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
