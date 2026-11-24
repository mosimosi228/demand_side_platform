package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist оставляет кампании, которые совпали по каждому типу вайтлиста.
func Whitelist(ctx context.Context, nativeAuction *Auction) error {
	traffic := bidrequest.TrafficOf(nativeAuction.BidRequest)
	tr := trace.From(ctx)
	before := nativeAuction.CampaignBits
	nativeAuction.CampaignBits = campaignlist.Allow(before, traffic, nativeAuction.Source)
	if tr != nil {
		tr.DropMissing(before, nativeAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainAllow(bitID, traffic, nativeAuction.Source)
		})
	}
	return nil
}

// Blacklist снимает кампании, которые попали в значение блеклиста.
func Blacklist(ctx context.Context, nativeAuction *Auction) error {
	traffic := bidrequest.TrafficOf(nativeAuction.BidRequest)
	tr := trace.From(ctx)
	before := nativeAuction.CampaignBits
	nativeAuction.CampaignBits = campaignlist.Deny(before, traffic, nativeAuction.Source)
	if tr != nil {
		tr.DropMissing(before, nativeAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainDeny(bitID, traffic, nativeAuction.Source)
		})
	}
	return nil
}
