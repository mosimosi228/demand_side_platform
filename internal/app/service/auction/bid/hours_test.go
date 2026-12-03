package bid

import (
	"context"
	"strings"
	"testing"
	"time"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func maskAt(days []int, hours []int) domain.Hours {
	raw := []byte(strings.Repeat("0", domain.HoursLen))
	for _, day := range days {
		for _, hour := range hours {
			raw[day*24+hour] = '1'
		}
	}
	h, err := domain.ParseHours(string(raw))
	if err != nil {
		panic(err)
	}
	return h
}

func TestApplyHoursMondayAndTuesday(t *testing.T) {
	c := domain.Campaign{BitID: 1, HoursKnown: true, Zone: "UTC"}
	monday := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC) // Monday
	c.Hours = maskAt([]int{0}, []int{9, 10, 11})
	kept, _ := ApplyHours(context.Background(), []domain.Campaign{c}, monday, time.UTC)
	if len(kept) != 1 {
		t.Fatal("monday 10")
	}
	kept, _ = ApplyHours(context.Background(), []domain.Campaign{c}, monday.Add(4*time.Hour), time.UTC)
	if len(kept) != 0 {
		t.Fatal("monday 14")
	}
	c.Hours = maskAt([]int{1}, []int{14, 15})
	tuesday := time.Date(2026, 6, 2, 14, 0, 0, 0, time.UTC)
	kept, _ = ApplyHours(context.Background(), []domain.Campaign{c}, tuesday, time.UTC)
	if len(kept) != 1 {
		t.Fatal("tuesday 14")
	}
	kept, _ = ApplyHours(context.Background(), []domain.Campaign{c}, tuesday.Add(3*time.Hour), time.UTC)
	if len(kept) != 0 {
		t.Fatal("tuesday 17")
	}
}

func TestApplyHoursAllOffSkipsTake(t *testing.T) {
	zeros, err := domain.ParseHours(strings.Repeat("0", 168))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{BitID: 1, ID: uuid.New(), HoursKnown: true, Hours: zeros, CPM: 3}
	kept, _ := ApplyHours(context.Background(), []domain.Campaign{c}, time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC), time.UTC)
	calls := 0
	idx := PickFunded(nil, func(int) bool {
		calls++
		return true
	})
	if len(kept) != 0 || idx != -1 || calls != 0 {
		t.Fatalf("kept %d idx %d calls %d", len(kept), idx, calls)
	}
}

func TestApplyHoursAllOn(t *testing.T) {
	c := domain.Campaign{BitID: 1, HoursKnown: true, Hours: domain.AllHours()}
	kept, _ := ApplyHours(context.Background(), []domain.Campaign{c}, time.Date(2026, 6, 1, 3, 0, 0, 0, time.UTC), time.UTC)
	if len(kept) != 1 {
		t.Fatal("all on")
	}
}

func TestApplyHoursUsesOwnerZone(t *testing.T) {
	c := domain.Campaign{BitID: 1, HoursKnown: true, Zone: "Europe/Moscow", Hours: maskAt([]int{0}, []int{13})}
	at := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	kept, _ := ApplyHours(context.Background(), []domain.Campaign{c}, at, time.UTC)
	if len(kept) != 1 {
		t.Fatal("moscow 13")
	}
	c.Hours = maskAt([]int{0}, []int{10})
	kept, _ = ApplyHours(context.Background(), []domain.Campaign{c}, at, time.UTC)
	if len(kept) != 0 {
		t.Fatal("utc hour must not match moscow cell")
	}
	c.Zone = ""
	c.Hours = maskAt([]int{0}, []int{10})
	kept, _ = ApplyHours(context.Background(), []domain.Campaign{c}, at, time.UTC)
	if len(kept) != 1 {
		t.Fatal("fallback utc")
	}
}

func TestHourReason(t *testing.T) {
	c := domain.Campaign{BitID: 7, HoursKnown: true, Zone: "Europe/Moscow"}
	at := time.Date(2026, 6, 1, 11, 0, 0, 0, time.UTC)
	tr := trace.New(7, uuid.Nil)
	ctx := trace.With(context.Background(), tr)
	ApplyHours(ctx, []domain.Campaign{c}, at, time.UTC)
	reason := tr.TakeReason()
	if !strings.Contains(reason, "понедельник") || !strings.Contains(reason, "14:00") || !strings.Contains(reason, "Europe/Moscow") {
		t.Fatalf("%s", reason)
	}
}
