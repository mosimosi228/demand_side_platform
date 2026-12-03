package stat

import (
	"testing"
	"time"
)

func TestFoldHoursMoscow(t *testing.T) {
	times := []time.Time{
		time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 6, 1, 22, 0, 0, 0, time.UTC),
	}
	got, err := FoldHours(times, "Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	if got["01.06.2026 13:00"] != 1 || got["02.06.2026 01:00"] != 1 {
		t.Fatalf("%v", got)
	}
}

func TestFoldHoursKeepsDaysApart(t *testing.T) {
	times := []time.Time{
		time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 2, 13, 0, 0, 0, time.UTC),
	}
	got, err := FoldHours(times, "Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	if got["01.12.2026 16:00"] != 1 || got["02.12.2026 16:00"] != 1 || len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

func TestBucketDateFollowsZone(t *testing.T) {
	late := time.Date(2026, 6, 1, 22, 0, 0, 0, time.UTC)
	day, hour, err := Bucket(late, "Europe/Moscow")
	if err != nil || day != "2026-06-02" || hour != "01:00" {
		t.Fatalf("%s %s %v", day, hour, err)
	}
}

func TestSourceTable(t *testing.T) {
	since := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	old := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	fresh := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	if SourceTable("date", old, since) != "stat_daily" {
		t.Fatal("old date")
	}
	if SourceTable("date", fresh, since) != "stat_hour" {
		t.Fatal("new date")
	}
	if SourceTable("hour", old, since) != "stat_hour" {
		t.Fatal("hour")
	}
}

func TestZoneChangeKeepsInstant(t *testing.T) {
	utc := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	_, moscow, err := Bucket(utc, "Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	_, east, err := Bucket(utc, "Asia/Vladivostok")
	if err != nil {
		t.Fatal(err)
	}
	if moscow == east || utc.Location() != time.UTC {
		t.Fatalf("%s %s", moscow, east)
	}
}
