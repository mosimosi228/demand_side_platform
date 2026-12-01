package bid

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

const (
	wseatReason = "владелец кампании не входит в wseat"
	bseatReason = "владелец кампании входит в bseat"
)

// ApplyWSeat оставляет кампании, чей owner_id есть в wseat.
// Пустой wseat никого не снимает. Сравнение — точная строка UUID в нижнем регистре.
func ApplyWSeat(ctx context.Context, req *openrtb2.BidRequest, campaigns []domain.Campaign) ([]domain.Campaign, []uint32) {
	var seats []string
	if req != nil {
		seats = req.WSeat
	}
	kept, dropped := splitWSeat(campaigns, seats)
	noteSeatDrops(ctx, dropped, wseatReason)
	return kept, campaignBits(kept)
}

// ApplyBSeat снимает кампании, чей owner_id есть в bseat.
func ApplyBSeat(ctx context.Context, req *openrtb2.BidRequest, campaigns []domain.Campaign) ([]domain.Campaign, []uint32) {
	var seats []string
	if req != nil {
		seats = req.BSeat
	}
	kept, dropped := splitBSeat(campaigns, seats)
	noteSeatDrops(ctx, dropped, bseatReason)
	return kept, campaignBits(kept)
}

func splitWSeat(campaigns []domain.Campaign, wseat []string) (kept, dropped []domain.Campaign) {
	if len(wseat) == 0 {
		return campaigns, nil
	}
	allowed := make(map[string]struct{}, len(wseat))
	for _, seat := range wseat {
		allowed[seat] = struct{}{}
	}
	for _, campaign := range campaigns {
		seat := ownerSeat(campaign.OwnerID)
		if _, ok := allowed[seat]; ok && seat != "" {
			kept = append(kept, campaign)
			continue
		}
		dropped = append(dropped, campaign)
	}
	return kept, dropped
}

func splitBSeat(campaigns []domain.Campaign, bseat []string) (kept, dropped []domain.Campaign) {
	if len(bseat) == 0 {
		return campaigns, nil
	}
	blocked := make(map[string]struct{}, len(bseat))
	for _, seat := range bseat {
		blocked[seat] = struct{}{}
	}
	for _, campaign := range campaigns {
		seat := ownerSeat(campaign.OwnerID)
		if seat != "" {
			if _, ok := blocked[seat]; ok {
				dropped = append(dropped, campaign)
				continue
			}
		}
		kept = append(kept, campaign)
	}
	return kept, dropped
}

func ownerSeat(owner uuid.UUID) string {
	if owner == uuid.Nil {
		return ""
	}
	return owner.String()
}

func campaignBits(campaigns []domain.Campaign) []uint32 {
	if len(campaigns) == 0 {
		return nil
	}
	bits := make([]uint32, len(campaigns))
	for i, campaign := range campaigns {
		bits[i] = campaign.BitID
	}
	return bits
}

func noteSeatDrops(ctx context.Context, dropped []domain.Campaign, reason string) {
	tr := trace.From(ctx)
	if tr == nil {
		return
	}
	for _, campaign := range dropped {
		tr.Drop(campaign.BitID, reason)
		if campaign.BitID == tr.TargetBitID {
			tr.SetReason(reason)
		}
	}
}
