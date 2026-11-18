package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

// FilterRequestTargets fills video facts and keeps campaigns that match the live filter.
func FilterRequestTargets(_ context.Context, videoAuction *Auction) error {
	facts := domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(videoAuction.BidRequest)}}

	if videoAuction.BidRequest.Imp[0].Video != nil && videoAuction.BidRequest.Imp[0].Video.Skip != nil {
		facts.Skippable = *videoAuction.BidRequest.Imp[0].Video.Skip == 1
	}

	videoAuction.Facts = facts
	targetFilter := filter.CampaignTargetFilter()

	if targetFilter == nil {
		videoAuction.CampaignBits = nil
		return nil
	}

	videoAuction.CampaignBits = campaignbits.Keep(videoAuction.CampaignBits, targetFilter.MatchVideo(facts))

	return nil
}
