package video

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

// FilterCreatives matches video creatives against schedule, badv, MIME, duration, placement, linearity, startdelay and skip.
func FilterCreatives(ctx context.Context, videoAuction *Auction) error {
	tr := trace.From(ctx)
	now := time.Now().Unix()
	videoObj := videoAuction.BidRequest.Imp[0].Video
	badv := videoAuction.BidRequest.BAdv

	keptBits := make([]uint32, 0, len(videoAuction.Campaigns))
	candidates := make([]Candidate, 0, len(videoAuction.Campaigns))

	for _, c := range videoAuction.Campaigns {
		matched := make([]domain.VideoCreative, 0, len(c.Video))
		for _, cr := range c.Video {
			if bid.VideoCreativeOK(cr, videoObj, now, badv) {
				matched = append(matched, cr)
			}
		}
		if len(matched) == 0 {
			if tr != nil {
				reason := explainVideoCreatives(c.Video, videoObj, now, badv)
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

	videoAuction.CampaignBits = keptBits
	videoAuction.Candidates = candidates
	return nil
}

func explainVideoCreatives(creatives []domain.VideoCreative, videoObj *openrtb2.Video, now int64, badv []string) string {
	if len(creatives) == 0 {
		return "У кампании нет видео-креативов"
	}
	parts := make([]string, 0, len(creatives))
	for i, cr := range creatives {
		reason := bid.ExplainVideoCreative(cr, videoObj, now, badv)
		if reason != "" {
			parts = append(parts, fmt.Sprintf("креатив #%d: %s", i+1, reason))
		}
	}
	if len(parts) == 0 {
		return "Подходящих видео-креативов не найдено"
	}
	return "Креативы не подошли — " + strings.Join(parts, "; ")
}
