package command

import (
	"testing"
	"time"

	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

func TestTitleForStaysFirstOfOwner(t *testing.T) {
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	first := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	owned := []Owned{
		{ID: first, CreatedAt: base},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), CreatedAt: base.Add(time.Hour)},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000003"), CreatedAt: base.Add(2 * time.Hour)},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000004"), CreatedAt: base.Add(3 * time.Hour)},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000005"), CreatedAt: base.Add(4 * time.Hour)},
	}
	if got := TitleFor(mapping.FormatTypeDisplay, owned, first, base, false); got != "Banner #1" {
		t.Fatalf("got %s", got)
	}
	if got := TitleFor(mapping.FormatTypeVideo, owned, owned[4].ID, owned[4].CreatedAt, false); got != "Video #5" {
		t.Fatalf("got %s", got)
	}
}

func TestTitleForFreshIsNextForThatOwner(t *testing.T) {
	owned := []Owned{{ID: uuid.New(), CreatedAt: time.Now()}}
	if got := TitleFor(mapping.FormatTypeUrl, owned, uuid.Nil, time.Now(), true); got != "URL #2" {
		t.Fatalf("got %s", got)
	}
	if got := TitleFor(mapping.FormatTypeNative, nil, uuid.Nil, time.Now(), true); got != "Native #1" {
		t.Fatalf("got %s", got)
	}
}

func TestTitleForOwnerChangeUsesCreatedAt(t *testing.T) {
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	moved := uuid.MustParse("00000000-0000-0000-0000-000000000009")
	owned := []Owned{
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000001"), CreatedAt: base},
		{ID: uuid.MustParse("00000000-0000-0000-0000-000000000002"), CreatedAt: base.Add(2 * time.Hour)},
	}
	if got := TitleFor(mapping.FormatTypeDisplay, owned, moved, base.Add(time.Hour), false); got != "Banner #2" {
		t.Fatalf("got %s", got)
	}
}
