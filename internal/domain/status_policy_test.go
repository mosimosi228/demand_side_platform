package domain

import "testing"

func TestNextStatus(t *testing.T) {
	got, err := NextStatus("", "active", false, true, false)
	if err != nil || got != "moderated" {
		t.Fatalf("create: %s %v", got, err)
	}
	if _, err = NextStatus("active", "deleted", true, false, false); err == nil {
		t.Fatal("deleted status must fail")
	}
	got, err = NextStatus("moderated", "active", true, false, false)
	if err != nil || got != "active" {
		t.Fatalf("moderate: %s %v", got, err)
	}
	got, err = NextStatus("active", "active", false, false, false)
	if err != nil || got != "moderated" {
		t.Fatalf("ordinary update: %s %v", got, err)
	}
	got, err = NextStatus("blocked", "blocked", false, false, false)
	if err != nil || got != "moderated" {
		t.Fatalf("ordinary update from blocked: %s %v", got, err)
	}
	got, err = NextStatus("active", "inactive", false, false, true)
	if err != nil || got != "inactive" {
		t.Fatalf("pause: %s %v", got, err)
	}
	got, err = NextStatus("inactive", "active", false, false, true)
	if err != nil || got != "active" {
		t.Fatalf("start: %s %v", got, err)
	}
	got, err = NextStatus("active", "inactive", false, false, false)
	if err != nil || got != "moderated" {
		t.Fatalf("status change with other edits: %s %v", got, err)
	}
	got, err = NextStatus("active", "active", false, false, true)
	if err != nil || got != "active" {
		t.Fatalf("weight or url: %s %v", got, err)
	}
	got, err = NextStatus("moderated", "active", false, false, true)
	if err != nil || got != "moderated" {
		t.Fatalf("leave moderation: %s %v", got, err)
	}
	got, err = NextStatus("active", "blocked", false, false, true)
	if err != nil || got != "moderated" {
		t.Fatalf("status only blocked: %s %v", got, err)
	}
}
