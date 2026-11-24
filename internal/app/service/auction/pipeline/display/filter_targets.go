package display

import (
	"context"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

type displayTargetExplainer interface {
	ExplainDisplay(bitID uint32, facts domain.DisplayBidRequestFacts) string
}

// FilterRequestTargets оставляет кампании, которые совпали с фактами этого запроса.
func FilterRequestTargets(ctx context.Context, displayAuction *Auction) error {
	facts, ok := dicts.Facts(ctx)

	if !ok {
		facts = domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(displayAuction.BidRequest), IsInApp: bidrequest.IsInApp(displayAuction.BidRequest)}
	}

	displayAuction.Facts = domain.DisplayBidRequestFacts{BidRequestFacts: facts}
	targetFilter := filter.CampaignTargetFilter()
	tr := trace.From(ctx)

	if targetFilter == nil {
		if tr != nil {
			reason := "Фильтр таргетов не инициализирован"
			tr.SetReason(reason)
			tr.DropAll(displayAuction.CampaignBits, reason)
		}
		displayAuction.CampaignBits = nil
		return nil
	}

	before := displayAuction.CampaignBits
	kept := campaignbits.Keep(before, targetFilter.MatchDisplay(displayAuction.Facts))
	if tr != nil {
		explainer, _ := targetFilter.(displayTargetExplainer)
		tr.DropMissing(before, kept, func(bitID uint32) string {
			if explainer != nil {
				return explainer.ExplainDisplay(bitID, displayAuction.Facts)
			}
			return "Кампания не совпала по таргетам запроса"
		})
	}
	displayAuction.CampaignBits = kept

	return nil
}
