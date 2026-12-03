package pipeline

import (
	"strings"
	"testing"
	"time"

	"ad-network/demand/internal/domain"
)

func TestScheduleFlagOpenHour(t *testing.T) {
	raw := []byte(strings.Repeat("0", domain.HoursLen))
	raw[10] = '1'
	now := time.Date(2026, 6, 1, 7, 0, 0, 0, time.UTC) // понедельник 10:00 в Москве
	ok, detail := ScheduleFlag(string(raw), "Europe/Moscow", now)
	if !ok || detail != "Сейчас показ по расписанию открыт" {
		t.Fatalf("%v %s", ok, detail)
	}
}

func TestScheduleFlagClosedHour(t *testing.T) {
	raw := []byte(strings.Repeat("0", domain.HoursLen))
	raw[10] = '1'
	now := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC) // понедельник 11:00 в Москве
	ok, detail := ScheduleFlag(string(raw), "Europe/Moscow", now)
	if ok || detail != "Сейчас показ по расписанию закрыт" {
		t.Fatalf("%v %s", ok, detail)
	}
}

func TestScheduleFlagAllWeekOpen(t *testing.T) {
	ok, _ := ScheduleFlag(domain.AllHours().String(), "Europe/Moscow", time.Date(2026, 6, 3, 2, 0, 0, 0, time.UTC))
	if !ok {
		t.Fatal("all hours")
	}
}
