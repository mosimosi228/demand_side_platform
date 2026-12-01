package display

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// FilterCreatives сверяет display-креативы с schedule, badv, размером баннера, MIME и btype.
func FilterCreatives(ctx context.Context, displayAuction *Auction) error {
	tr := trace.From(ctx)
	now := time.Now().Unix()
	banner := displayAuction.BidRequest.Imp[0].Banner
	badv := displayAuction.BidRequest.BAdv
	if bannerBlocksImageAndIframe(banner) {
		const reason = "banner.btype запрещает и XHTML-баннер, и iframe"
		if tr != nil {
			for _, campaign := range displayAuction.Campaigns {
				tr.Drop(campaign.BitID, reason)
				if campaign.BitID == tr.TargetBitID {
					tr.SetReason(reason)
				}
			}
		}
		displayAuction.CampaignBits = nil
		displayAuction.Candidates = nil
		return nil
	}

	keptBits := make([]uint32, 0, len(displayAuction.Campaigns))
	candidates := make([]Candidate, 0, len(displayAuction.Campaigns))

	for _, c := range displayAuction.Campaigns {
		matched := make([]domain.DisplayCreative, 0, len(c.Display))
		for _, cr := range c.Display {
			if bid.DisplayCreativeOK(cr, banner, now, badv) {
				matched = append(matched, cr)
			}
		}
		if len(matched) == 0 {
			if tr != nil {
				reason := explainDisplayCreatives(c.Display, banner, now, badv)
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

	displayAuction.CampaignBits = keptBits
	displayAuction.Candidates = candidates
	return nil
}

func bannerBlocksImageAndIframe(banner *openrtb2.Banner) bool {
	if banner == nil {
		return false
	}
	image, iframe := false, false
	for _, kind := range banner.BType {
		switch kind {
		case openrtb2.BannerAdTypeXHTMLBannerAd:
			image = true
		case openrtb2.BannerAdTypeIframe:
			iframe = true
		}
	}
	return image && iframe
}

func explainDisplayCreatives(creatives []domain.DisplayCreative, banner *openrtb2.Banner, now int64, badv []string) string {
	if len(creatives) == 0 {
		return "У кампании нет баннерных креативов"
	}
	parts := make([]string, 0, len(creatives))
	for i, cr := range creatives {
		reason := bid.ExplainDisplayCreative(cr, banner, now, badv)
		if reason != "" {
			parts = append(parts, fmt.Sprintf("креатив #%d: %s", i+1, reason))
		}
	}
	if len(parts) == 0 {
		return "Подходящих баннерных креативов не найдено"
	}
	return "Креативы не подошли — " + strings.Join(parts, "; ")
}
