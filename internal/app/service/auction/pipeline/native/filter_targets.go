package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"ad-network/demand/utils/campaignbits"
)

type nativeTargetExplainer interface {
	ExplainNative(bitID uint32, facts domain.NativeBidRequestFacts) string
}

// FilterRequestTargets оставляет кампании, которые совпали с фактами этого запроса.
func FilterRequestTargets(ctx context.Context, nativeAuction *Auction) error {
	facts, ok := dicts.Facts(ctx)

	if !ok {
		facts = domain.BidRequestFacts{IsIPv6: bidrequest.IPv6(nativeAuction.BidRequest), IsInApp: bidrequest.IsInApp(nativeAuction.BidRequest)}
	}

	nativeReq := bid.ParseNativeRequest(nativeAuction.BidRequest)
	nativeAuction.NativeReq = nativeReq

	nf := domain.NativeBidRequestFacts{BidRequestFacts: facts}
	if nativeReq != nil {
		if nativeReq.Context > 0 {
			nf.Context = uint64(nativeReq.Context)
		}
		if nativeReq.PlcmtType > 0 {
			nf.PlacementType = uint64(nativeReq.PlcmtType)
		}
	}
	nativeAuction.Facts = nf

	targetFilter := filter.CampaignTargetFilter()
	tr := trace.From(ctx)
	if targetFilter == nil {
		if tr != nil {
			reason := "Фильтр таргетов не инициализирован"
			tr.SetReason(reason)
			tr.DropAll(nativeAuction.CampaignBits, reason)
		}
		nativeAuction.CampaignBits = nil
		return nil
	}

	before := nativeAuction.CampaignBits
	kept := campaignbits.Keep(before, targetFilter.MatchNative(nativeAuction.Facts))
	if tr != nil {
		explainer, _ := targetFilter.(nativeTargetExplainer)
		tr.DropMissing(before, kept, func(bitID uint32) string {
			if explainer != nil {
				return explainer.ExplainNative(bitID, nativeAuction.Facts)
			}
			return "Кампания не совпала по таргетам запроса"
		})
	}
	nativeAuction.CampaignBits = kept

	return nil
}
