package domain

import (
	"testing"
	"time"
)

func TestWholeHour(t *testing.T) {
	year := 2026
	for _, name := range []string{"Europe/Moscow", "America/New_York"} {
		if !WholeHour(name, year) {
			t.Fatalf("%s", name)
		}
	}
	if WholeHour("Asia/Kolkata", year) {
		t.Fatal("kolkata")
	}
	if WholeHour("Asia/Kathmandu", year) {
		t.Fatal("kathmandu")
	}
	if WholeHour("no/such", year) {
		t.Fatal("missing")
	}
}

func TestZoneOffset(t *testing.T) {
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	off, err := ZoneOffset("Europe/Moscow", at)
	if err != nil || off != 3 {
		t.Fatalf("moscow %d %v", off, err)
	}
	if _, err := ZoneOffset("Asia/Kolkata", at); err == nil {
		t.Fatal("half hour")
	}
}

func TestShiftBetween(t *testing.T) {
	raw := []byte(repeatHours(168, '0'))
	raw[10] = '1'
	h, err := ParseHours(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	got, err := ShiftBetween(h, "Europe/Moscow", "Asia/Vladivostok", at)
	if err != nil || !got.Allows(0, 17) {
		t.Fatalf("shift %s %v", got.String(), err)
	}
	same, err := ShiftBetween(h, "Europe/Moscow", "Europe/Moscow", at)
	if err != nil || !same.Allows(0, 10) || same.Count() != 1 {
		t.Fatal("same zone")
	}
	back, err := ShiftBetween(got, "Asia/Vladivostok", "Europe/Moscow", at)
	if err != nil || !back.Allows(0, 10) {
		t.Fatal("back")
	}
}

func TestDayAction(t *testing.T) {
	day := func(y, m, d int) time.Time {
		return time.Date(y, time.Month(m), d, 15, 0, 0, 0, time.UTC)
	}
	if DayAction(day(2026, 11, 25), day(2026, 11, 26)) != DayCatchUp {
		t.Fatal("east")
	}
	if DayAction(day(2026, 11, 25), day(2026, 11, 25)) != DayKeep {
		t.Fatal("same")
	}
	if DayAction(day(2026, 11, 26), day(2026, 11, 25)) != DayKeep {
		t.Fatal("west")
	}
}

func TestLocalClock(t *testing.T) {
	ten := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	day, hour, err := LocalClock(ten, "Europe/Moscow")
	if err != nil || hour != 13 || day.Day() != 1 {
		t.Fatalf("13:00 %v %d %v", day, hour, err)
	}
	late := time.Date(2026, 6, 1, 22, 0, 0, 0, time.UTC)
	day, hour, err = LocalClock(late, "Europe/Moscow")
	if err != nil || hour != 1 || day.Day() != 2 {
		t.Fatalf("next day %v %d %v", day, hour, err)
	}

	winter := time.Date(2026, 1, 15, 15, 0, 0, 0, time.UTC)
	summer := time.Date(2026, 7, 15, 15, 0, 0, 0, time.UTC)
	_, wh, err := LocalClock(winter, "America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	_, sh, err := LocalClock(summer, "America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if wh == sh {
		t.Fatalf("dst hours equal %d", wh)
	}
}

func TestWholeHourZones(t *testing.T) {
	zones := WholeHourZones(2026)
	has := func(name string) bool {
		for _, z := range zones {
			if z == name {
				return true
			}
		}
		return false
	}
	if !has("Europe/Moscow") || !has("America/New_York") {
		t.Fatal("expected zones")
	}
	if has("Asia/Kolkata") || has("Asia/Kathmandu") || has("Asia/Kabul") {
		t.Fatal("fractional zone listed")
	}
}
