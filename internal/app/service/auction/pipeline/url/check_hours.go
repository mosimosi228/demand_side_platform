package url

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/budget"
)

// CheckHours снимает кампании вне недельной маски до подбора креативов.
func CheckHours(ctx context.Context, urlAuction *Auction) error {
	urlAuction.Campaigns, urlAuction.CampaignBits = bid.ApplyHours(ctx, urlAuction.Campaigns, time.Now(), dayLocation())
	return nil
}

func dayLocation() *time.Location {
	if b := budget.Current(); b != nil {
		return b.DayLocation()
	}
	return time.UTC
}
