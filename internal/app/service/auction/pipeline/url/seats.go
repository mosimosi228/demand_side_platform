package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
)

// CheckWSeat оставляет кампании, чей владелец есть в wseat.
func CheckWSeat(ctx context.Context, urlAuction *Auction) error {
	urlAuction.Campaigns, urlAuction.CampaignBits = bid.ApplyWSeat(ctx, urlAuction.BidRequest, urlAuction.Campaigns)
	return nil
}

// CheckBSeat снимает кампании, чей владелец есть в bseat.
func CheckBSeat(ctx context.Context, urlAuction *Auction) error {
	urlAuction.Campaigns, urlAuction.CampaignBits = bid.ApplyBSeat(ctx, urlAuction.BidRequest, urlAuction.Campaigns)
	return nil
}
