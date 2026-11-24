package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist оставляет кампании, которые совпали по каждому типу вайтлиста.
func Whitelist(ctx context.Context, urlAuction *Auction) error {
	traffic := bidrequest.TrafficOf(urlAuction.BidRequest)
	tr := trace.From(ctx)
	before := urlAuction.CampaignBits
	urlAuction.CampaignBits = campaignlist.Allow(before, traffic, urlAuction.Source)
	if tr != nil {
		tr.DropMissing(before, urlAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainAllow(bitID, traffic, urlAuction.Source)
		})
	}
	return nil
}

// Blacklist снимает кампании, которые попали в значение блеклиста.
func Blacklist(ctx context.Context, urlAuction *Auction) error {
	traffic := bidrequest.TrafficOf(urlAuction.BidRequest)
	tr := trace.From(ctx)
	before := urlAuction.CampaignBits
	urlAuction.CampaignBits = campaignlist.Deny(before, traffic, urlAuction.Source)
	if tr != nil {
		tr.DropMissing(before, urlAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainDeny(bitID, traffic, urlAuction.Source)
		})
	}
	return nil
}
