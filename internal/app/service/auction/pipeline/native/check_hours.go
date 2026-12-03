package native

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/budget"
)

// CheckHours снимает кампании вне недельной маски до подбора креативов.
func CheckHours(ctx context.Context, nativeAuction *Auction) error {
	nativeAuction.Campaigns, nativeAuction.CampaignBits = bid.ApplyHours(ctx, nativeAuction.Campaigns, time.Now(), dayLocation())
	return nil
}

func dayLocation() *time.Location {
	if b := budget.Current(); b != nil {
		return b.DayLocation()
	}
	return time.UTC
}
