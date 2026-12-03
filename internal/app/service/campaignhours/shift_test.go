package campaignhours

import (
	"strings"
	"testing"
	"time"
)

func TestDefaultMask(t *testing.T) {
	got := DefaultMask()
	if len(got) != 168 || strings.Count(got, "1") != 168 {
		t.Fatalf("%s", got)
	}
}

func TestShiftAllOwnerZones(t *testing.T) {
	base := strings.Repeat("0", 168)
	raw := []byte(base)
	raw[10] = '1'
	mask := string(raw)
	other := strings.Repeat("0", 168)
	at := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	got, err := ShiftAll([]string{mask, mask}, "Europe/Moscow", "Asia/Vladivostok", at)
	if err != nil || len(got) != 2 {
		t.Fatal(err)
	}
	for _, item := range got {
		if item[17] != '1' || item[10] != '0' {
			t.Fatalf("mask %s", item)
		}
	}
	if other[10] == '1' {
		t.Fatal("foreign mask moved")
	}
	same, err := ShiftAll([]string{mask}, "Europe/Moscow", "Europe/Moscow", at)
	if err != nil || same[0][10] != '1' {
		t.Fatal("same zone")
	}
}
