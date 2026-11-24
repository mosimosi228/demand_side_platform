package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/utils/bidrequest"
)

// Whitelist оставляет кампании, которые совпали по каждому типу вайтлиста.
func Whitelist(ctx context.Context, displayAuction *Auction) error {
	traffic := bidrequest.TrafficOf(displayAuction.BidRequest)
	tr := trace.From(ctx)
	before := displayAuction.CampaignBits
	displayAuction.CampaignBits = campaignlist.Allow(before, traffic, displayAuction.Source)
	if tr != nil {
		tr.DropMissing(before, displayAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainAllow(bitID, traffic, displayAuction.Source)
		})
	}
	return nil
}

// Blacklist снимает кампании, которые попали в значение блеклиста.
func Blacklist(ctx context.Context, displayAuction *Auction) error {
	traffic := bidrequest.TrafficOf(displayAuction.BidRequest)
	tr := trace.From(ctx)
	before := displayAuction.CampaignBits
	displayAuction.CampaignBits = campaignlist.Deny(before, traffic, displayAuction.Source)
	if tr != nil {
		tr.DropMissing(before, displayAuction.CampaignBits, func(bitID uint32) string {
			return campaignlist.ExplainDeny(bitID, traffic, displayAuction.Source)
		})
	}
	return nil
}
