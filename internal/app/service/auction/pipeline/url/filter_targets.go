package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

type urlTargetExplainer interface {
	ExplainURL(bitID uint32, facts domain.URLBidRequestFacts) string
}

// FilterRequestTargets оставляет кампании, которые совпали с фактами этого запроса.
func FilterRequestTargets(ctx context.Context, urlAuction *Auction) error {
	facts, ok := dicts.Facts(ctx)

	if !ok {
		facts = domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(urlAuction.BidRequest), IsInApp: bidrequest.IsInApp(urlAuction.BidRequest)}
	}

	urlAuction.Facts = domain.URLBidRequestFacts{BidRequestFacts: facts}
	targetFilter := filter.CampaignTargetFilter()
	tr := trace.From(ctx)

	if targetFilter == nil {
		if tr != nil {
			reason := "Фильтр таргетов не инициализирован"
			tr.SetReason(reason)
			tr.DropAll(urlAuction.CampaignBits, reason)
		}
		urlAuction.CampaignBits = nil
		return nil
	}

	before := urlAuction.CampaignBits
	kept := campaignbits.Keep(before, targetFilter.MatchURL(urlAuction.Facts))
	if tr != nil {
		explainer, _ := targetFilter.(urlTargetExplainer)
		tr.DropMissing(before, kept, func(bitID uint32) string {
			if explainer != nil {
				return explainer.ExplainURL(bitID, urlAuction.Facts)
			}
			return "Кампания не совпала по таргетам запроса"
		})
	}
	urlAuction.CampaignBits = kept

	return nil
}
