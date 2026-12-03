package bid

import (
	"context"
	"fmt"
	"time"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
)

var weekdays = [...]string{
	"понедельник",
	"вторник",
	"среда",
	"четверг",
	"пятница",
	"суббота",
	"воскресенье",
}

// ApplyHours снимает кампании, у которых этот местный час выключен.
// Маска без HoursKnown час не ограничивает.
func ApplyHours(ctx context.Context, campaigns []domain.Campaign, now time.Time, fallback *time.Location) ([]domain.Campaign, []uint32) {
	if fallback == nil {
		fallback = time.UTC
	}
	kept := make([]domain.Campaign, 0, len(campaigns))
	for _, campaign := range campaigns {
		if HourOK(campaign, now, fallback) {
			kept = append(kept, campaign)
			continue
		}
		noteHourDrop(ctx, campaign, now, fallback)
	}
	return kept, campaignBits(kept)
}

// HourOK — кампания может купить этот момент.
func HourOK(c domain.Campaign, now time.Time, fallback *time.Location) bool {
	if !c.HoursKnown {
		return true
	}
	local := now.In(zoneOf(c, fallback))
	return c.Hours.Allows(domain.MondayIndex(int(local.Weekday())), local.Hour())
}

// HourReason — текст трейса с местным днём, часом и поясом.
func HourReason(c domain.Campaign, now time.Time, fallback *time.Location) string {
	loc := zoneOf(c, fallback)
	local := now.In(loc)
	name := c.Zone
	if name == "" {
		name = loc.String()
	}
	day := weekdays[domain.MondayIndex(int(local.Weekday()))]
	return fmt.Sprintf("вне расписания (%s %02d:00, %s)", day, local.Hour(), name)
}

func zoneOf(c domain.Campaign, fallback *time.Location) *time.Location {
	if c.Zone != "" {
		if loc, err := time.LoadLocation(c.Zone); err == nil {
			return loc
		}
	}
	if fallback != nil {
		return fallback
	}
	if b := budget.Current(); b != nil {
		return b.DayLocation()
	}
	return time.UTC
}

func noteHourDrop(ctx context.Context, campaign domain.Campaign, now time.Time, fallback *time.Location) {
	tr := trace.From(ctx)
	if tr == nil {
		return
	}
	reason := HourReason(campaign, now, fallback)
	tr.Drop(campaign.BitID, reason)
	if campaign.BitID == tr.TargetBitID {
		tr.SetReason(reason)
	}
}
