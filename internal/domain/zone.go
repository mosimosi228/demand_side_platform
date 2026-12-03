package domain

import (
	"fmt"
	"time"
)

// DayMove — что делать с дневным лимитом при смене календарной даты.
type DayMove int

const (
	DayKeep DayMove = iota
	DayCatchUp
)

// ZoneOffset — целое смещение пояса в часах на момент at.
func ZoneOffset(name string, at time.Time) (int, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return 0, fmt.Errorf("%w: timezone", ErrValidation)
	}
	_, sec := at.In(loc).Zone()
	if sec%3600 != 0 {
		return 0, fmt.Errorf("%w: timezone offset", ErrValidation)
	}
	return sec / 3600, nil
}

// WholeHour — смещение 1 января и 1 июля кратно часу.
func WholeHour(name string, year int) bool {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return false
	}
	for _, month := range []time.Month{time.January, time.July} {
		probe := time.Date(year, month, 1, 12, 0, 0, 0, time.UTC)
		_, sec := probe.In(loc).Zone()
		if sec%3600 != 0 {
			return false
		}
	}
	return true
}

// ShiftBetween переносит маску с пояса from на пояс to, сохраняя абсолютный час.
// Одинаковые имена маску не меняют. delta = смещение to минус смещение from.
func ShiftBetween(h Hours, from, to string, at time.Time) (Hours, error) {
	if from == to {
		return h, nil
	}
	oldOff, err := ZoneOffset(from, at)
	if err != nil {
		return Hours{}, err
	}
	newOff, err := ZoneOffset(to, at)
	if err != nil {
		return Hours{}, err
	}
	return h.Shift(newOff - oldOff), nil
}

// DayAction сравнивает календарные даты. Более поздняя today — один догон.
func DayAction(budgetDay, today time.Time) DayMove {
	b := time.Date(budgetDay.Year(), budgetDay.Month(), budgetDay.Day(), 0, 0, 0, 0, time.UTC)
	t := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if b.IsZero() || t.After(b) {
		return DayCatchUp
	}
	return DayKeep
}

// LocalClock переводит момент UTC в календарную дату и час пояса.
func LocalClock(utc time.Time, name string) (time.Time, int, error) {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.Time{}, 0, fmt.Errorf("%w: timezone", ErrValidation)
	}
	local := utc.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return day, local.Hour(), nil
}

// WholeHourZones — пояса с целым смещением в январе и июле year.
func WholeHourZones(year int) []string {
	out := make([]string, 0, len(zoneNames))
	for _, name := range zoneNames {
		if WholeHour(name, year) {
			out = append(out, name)
		}
	}
	return out
}

// zoneNames — зашитый список IANA, без чтения каталога поясов на запросе.
var zoneNames = []string{
	"Africa/Abidjan",
	"Africa/Accra",
	"Africa/Addis_Ababa",
	"Africa/Algiers",
	"Africa/Cairo",
	"Africa/Casablanca",
	"Africa/Johannesburg",
	"Africa/Lagos",
	"Africa/Nairobi",
	"America/Anchorage",
	"America/Argentina/Buenos_Aires",
	"America/Bogota",
	"America/Chicago",
	"America/Denver",
	"America/Halifax",
	"America/Los_Angeles",
	"America/Mexico_City",
	"America/New_York",
	"America/Phoenix",
	"America/Sao_Paulo",
	"America/St_Johns",
	"America/Toronto",
	"Asia/Almaty",
	"Asia/Baghdad",
	"Asia/Bangkok",
	"Asia/Dhaka",
	"Asia/Dubai",
	"Asia/Hong_Kong",
	"Asia/Jakarta",
	"Asia/Jerusalem",
	"Asia/Kabul",
	"Asia/Kathmandu",
	"Asia/Kolkata",
	"Asia/Krasnoyarsk",
	"Asia/Omsk",
	"Asia/Seoul",
	"Asia/Shanghai",
	"Asia/Singapore",
	"Asia/Tashkent",
	"Asia/Tehran",
	"Asia/Tokyo",
	"Asia/Vladivostok",
	"Asia/Yekaterinburg",
	"Atlantic/Reykjavik",
	"Australia/Adelaide",
	"Australia/Perth",
	"Australia/Sydney",
	"Europe/Berlin",
	"Europe/Helsinki",
	"Europe/Istanbul",
	"Europe/Kaliningrad",
	"Europe/London",
	"Europe/Madrid",
	"Europe/Moscow",
	"Europe/Paris",
	"Europe/Samara",
	"Pacific/Auckland",
	"Pacific/Honolulu",
	"UTC",
}
