package pipeline

import (
	"context"
	"errors"
	"strings"
	"time"

	"ad-network/demand/internal/app/service/usersettings"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"github.com/jackc/pgx/v5"
)

// WithinSchedule — флаг, открыт ли текущий час расписания кампании.
func WithinSchedule(ctx context.Context, state *State) error {
	mask := domain.AllHours().String()
	row, err := db.Q.GetCampaignHours(ctx, state.CampaignID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil && row != nil && strings.TrimSpace(row.Hours) != "" {
		mask = strings.TrimSpace(row.Hours)
	}
	camp, err := db.Q.GetCampaign(ctx, state.CampaignID)
	if err != nil {
		return err
	}
	zone := usersettings.Fallback()
	if camp.OwnerID != nil {
		zone = usersettings.Name(*camp.OwnerID)
	}
	ok, detail := ScheduleFlag(mask, zone, time.Now())
	state.Checks = append(state.Checks, Check{Code: "schedule", OK: ok, Detail: detail})
	return nil
}

// ScheduleFlag говорит, покупает ли кампания в этот момент по недельной маске.
func ScheduleFlag(mask, zone string, now time.Time) (bool, string) {
	hours, err := domain.ParseHours(strings.TrimSpace(mask))
	if err != nil {
		return true, "Расписание не ограничивает показ"
	}
	if zone == "" {
		zone = usersettings.Fallback()
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	if hours.Allows(domain.MondayIndex(int(local.Weekday())), local.Hour()) {
		return true, "Сейчас показ по расписанию открыт"
	}
	return false, "Сейчас показ по расписанию закрыт"
}
