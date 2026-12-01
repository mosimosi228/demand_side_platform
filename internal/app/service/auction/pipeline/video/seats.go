package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
)

// CheckWSeat оставляет кампании, чей владелец есть в wseat.
func CheckWSeat(ctx context.Context, videoAuction *Auction) error {
	videoAuction.Campaigns, videoAuction.CampaignBits = bid.ApplyWSeat(ctx, videoAuction.BidRequest, videoAuction.Campaigns)
	return nil
}

// CheckBSeat снимает кампании, чей владелец есть в bseat.
func CheckBSeat(ctx context.Context, videoAuction *Auction) error {
	videoAuction.Campaigns, videoAuction.CampaignBits = bid.ApplyBSeat(ctx, videoAuction.BidRequest, videoAuction.Campaigns)
	return nil
}
