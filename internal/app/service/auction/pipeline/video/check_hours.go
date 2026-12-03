package video

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/budget"
)

// CheckHours снимает кампании вне недельной маски до подбора креативов.
func CheckHours(ctx context.Context, videoAuction *Auction) error {
	videoAuction.Campaigns, videoAuction.CampaignBits = bid.ApplyHours(ctx, videoAuction.Campaigns, time.Now(), dayLocation())
	return nil
}

func dayLocation() *time.Location {
	if b := budget.Current(); b != nil {
		return b.DayLocation()
	}
	return time.UTC
}
