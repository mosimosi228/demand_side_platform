package display

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/budget"
)

// CheckHours снимает кампании вне недельной маски до подбора креативов.
func CheckHours(ctx context.Context, displayAuction *Auction) error {
	displayAuction.Campaigns, displayAuction.CampaignBits = bid.ApplyHours(ctx, displayAuction.Campaigns, time.Now(), dayLocation())
	return nil
}

func dayLocation() *time.Location {
	if b := budget.Current(); b != nil {
		return b.DayLocation()
	}
	return time.UTC
}
