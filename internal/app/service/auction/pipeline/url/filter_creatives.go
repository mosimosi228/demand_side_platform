package url

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
)

// FilterCreatives matches URL creatives against status, schedule, badv and redirect_url.
func FilterCreatives(ctx context.Context, urlAuction *Auction) error {
	tr := trace.From(ctx)
	now := time.Now().Unix()
	badv := urlAuction.BidRequest.BAdv

	keptBits := make([]uint32, 0, len(urlAuction.Campaigns))
	candidates := make([]Candidate, 0, len(urlAuction.Campaigns))

	for _, c := range urlAuction.Campaigns {
		matched := make([]domain.URLCreative, 0, len(c.URL))
		for _, cr := range c.URL {
			if bid.URLCreativeOK(cr, now, badv) {
				matched = append(matched, cr)
			}
		}
		if len(matched) == 0 {
			if tr != nil {
				reason := explainURLCreatives(c.URL, now, badv)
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

	urlAuction.CampaignBits = keptBits
	urlAuction.Candidates = candidates
	return nil
}

func explainURLCreatives(creatives []domain.URLCreative, now int64, badv []string) string {
	if len(creatives) == 0 {
		return "У кампании нет URL-креативов"
	}
	parts := make([]string, 0, len(creatives))
	for i, cr := range creatives {
		reason := bid.ExplainURLCreative(cr, now, badv)
		if reason != "" {
			parts = append(parts, fmt.Sprintf("креатив #%d: %s", i+1, reason))
		}
	}
	if len(parts) == 0 {
		return "Подходящих URL-креативов не найдено"
	}
	return "Креативы не подошли — " + strings.Join(parts, "; ")
}
