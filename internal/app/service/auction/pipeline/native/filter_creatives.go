package native

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCreatives matches native creatives against schedule, badv and requested native assets.
func FilterCreatives(ctx context.Context, nativeAuction *Auction) error {
	tr := trace.From(ctx)
	now := time.Now().Unix()
	if nativeAuction.NativeReq == nil {
		nativeAuction.NativeReq = bid.ParseNativeRequest(nativeAuction.BidRequest)
	}
	nativeReq := nativeAuction.NativeReq
	badv := nativeAuction.BidRequest.BAdv

	keptBits := make([]uint32, 0, len(nativeAuction.Campaigns))
	candidates := make([]Candidate, 0, len(nativeAuction.Campaigns))

	for _, c := range nativeAuction.Campaigns {
		matched := make([]domain.NativeCreative, 0, len(c.Native))
		for _, cr := range c.Native {
			if bid.NativeCreativeOK(cr, nativeReq, now, badv) {
				matched = append(matched, cr)
			}
		}
		if len(matched) == 0 {
			if tr != nil {
				reason := explainNativeCreatives(c.Native, nativeReq, now, badv)
				tr.Drop(c.BitID, reason)
				if c.BitID == tr.TargetBitID {
					tr.SetReason(reason)
				}
			}
			continue
		}
		keptBits = append(keptBits, c.BitID)
		candidates = append(candidates, Candidate{Campaign: c, Creatives: matched})
	}

	nativeAuction.CampaignBits = keptBits
	nativeAuction.Candidates = candidates
	return nil
}

func explainNativeCreatives(creatives []domain.NativeCreative, nativeReq *bid.NativeRequest, now int64, badv []string) string {
	if len(creatives) == 0 {
		return "У кампании нет native-креативов"
	}
	parts := make([]string, 0, len(creatives))
	for i, cr := range creatives {
		reason := bid.ExplainNativeCreative(cr, nativeReq, now, badv)
		if reason != "" {
			parts = append(parts, fmt.Sprintf("креатив #%d: %s", i+1, reason))
		}
	}
	if len(parts) == 0 {
		return "Подходящих native-креативов не найдено"
	}
	return "Креативы не подошли — " + strings.Join(parts, "; ")
}
