package video

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

type videoTargetExplainer interface {
	ExplainVideo(bitID uint32, facts domain.VideoBidRequestFacts) string
}

// FilterRequestTargets оставляет кампании, которые совпали с фактами этого запроса.
func FilterRequestTargets(ctx context.Context, videoAuction *Auction) error {
	shared, ok := dicts.Facts(ctx)

	if !ok {
		shared = domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(videoAuction.BidRequest), IsInApp: bidrequest.IsInApp(videoAuction.BidRequest)}
	}

	facts := domain.VideoBidRequestFacts{BidRequestFacts: shared}
	videoAuction.Facts = facts
	targetFilter := filter.CampaignTargetFilter()
	tr := trace.From(ctx)

	if targetFilter == nil {
		if tr != nil {
			reason := "Фильтр таргетов не инициализирован"
			tr.SetReason(reason)
			tr.DropAll(videoAuction.CampaignBits, reason)
		}
		videoAuction.CampaignBits = nil
		return nil
	}

	before := videoAuction.CampaignBits
	kept := campaignbits.Keep(before, targetFilter.MatchVideo(facts))
	if tr != nil {
		explainer, _ := targetFilter.(videoTargetExplainer)
		tr.DropMissing(before, kept, func(bitID uint32) string {
			if explainer != nil {
				return explainer.ExplainVideo(bitID, facts)
			}
			return "Кампания не совпала по таргетам запроса"
		})
	}
	videoAuction.CampaignBits = kept

	return nil
}
