package stat

import (
	"fmt"
	"time"

	"ad-network/demand/internal/domain"
)

// HourlySince — с этой даты дневная группировка читает stat_hour.
// Более ранний период остаётся на stat_daily.
var HourlySince = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// Bucket переводит UTC-час в календарный день и подпись часа пояса.
func Bucket(utc time.Time, zone string) (string, string, error) {
	day, hour, err := domain.LocalClock(utc.UTC(), zone)
	if err != nil {
		return "", "", err
	}
	return day.Format("2006-01-02"), fmt.Sprintf("%02d:00", hour), nil
}

// HourGroupFormat — подпись часа в отчёте: день и час, чтобы два дня не склеивались.
const HourGroupFormat = "%d.%m.%Y %H:%i"

// HourLabel — «02.12.2026 16:00» в поясе отчёта.
func HourLabel(utc time.Time, zone string) (string, error) {
	day, hour, err := Bucket(utc, zone)
	if err != nil {
		return "", err
	}
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		return "", err
	}
	return parsed.Format("02.01.2006") + " " + hour, nil
}

// FoldHours считает события по дню и часу пояса.
func FoldHours(times []time.Time, zone string) (map[string]int, error) {
	out := map[string]int{}
	for _, item := range times {
		label, err := HourLabel(item, zone)
		if err != nil {
			return nil, err
		}
		out[label]++
	}
	return out, nil
}

// SourceTable выбирает дневной или часовой rollup.
// group hour всегда stat_hour. date — stat_hour только если период не старше since.
func SourceTable(group string, from, since time.Time) string {
	if group == "hour" {
		return "stat_hour"
	}
	if group == "date" && !since.IsZero() && !from.Before(since) {
		return "stat_hour"
	}
	return "stat_daily"
}
