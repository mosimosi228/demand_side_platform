package command

import (
	"testing"
	"time"

	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

func TestTitleForIsSystemWide(t *testing.T) {
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	first := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	rows := []Stamp{
		{ID: first, CreatedAt: base},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), CreatedAt: base.Add(time.Hour)},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), CreatedAt: base.Add(2 * time.Hour)},
	}
	if got := TitleFor(mapping.FormatTypeDisplay, rows, first, base, false); got != "Banner Auction #1" {
		t.Fatalf("got %s", got)
	}
	if got := TitleFor(mapping.FormatTypeVideo, rows, rows[2].ID, rows[2].CreatedAt, false); got != "Video Auction #3" {
		t.Fatalf("got %s", got)
	}
}

func TestTitleForFreshIsNext(t *testing.T) {
	rows := []Stamp{{ID: uuid.New(), CreatedAt: time.Now()}}
	if got := TitleFor(mapping.FormatTypeUrl, rows, uuid.Nil, time.Now(), true); got != "URL Auction #2" {
		t.Fatalf("got %s", got)
	}
	if got := TitleFor(mapping.FormatTypeNative, nil, uuid.Nil, time.Now(), true); got != "Native Auction #1" {
		t.Fatalf("got %s", got)
	}
}
