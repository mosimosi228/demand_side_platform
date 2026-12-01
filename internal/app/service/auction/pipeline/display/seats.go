package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
)

// CheckWSeat оставляет кампании, чей владелец есть в wseat.
func CheckWSeat(ctx context.Context, displayAuction *Auction) error {
	displayAuction.Campaigns, displayAuction.CampaignBits = bid.ApplyWSeat(ctx, displayAuction.BidRequest, displayAuction.Campaigns)
	return nil
}

// CheckBSeat снимает кампании, чей владелец есть в bseat.
func CheckBSeat(ctx context.Context, displayAuction *Auction) error {
	displayAuction.Campaigns, displayAuction.CampaignBits = bid.ApplyBSeat(ctx, displayAuction.BidRequest, displayAuction.Campaigns)
	return nil
}
