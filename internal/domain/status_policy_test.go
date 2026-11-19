package domain

import "testing"

func TestNextStatus(t *testing.T) {
	got, err := NextStatus("", "active", false, true)
	if err != nil || got != "moderated" {
		t.Fatalf("create: %s %v", got, err)
	}
	if _, err = NextStatus("active", "deleted", true, false); err == nil {
		t.Fatal("deleted status must fail")
	}
	got, err = NextStatus("moderated", "active", true, false)
	if err != nil || got != "active" {
		t.Fatalf("moderate: %s %v", got, err)
	}
	if _, err = NextStatus("moderated", "active", false, false); err == nil {
		t.Fatal("leave moderation")
	}
	got, err = NextStatus("moderated", "moderated", false, false)
	if err != nil || got != "moderated" {
		t.Fatalf("keep moderated: %s %v", got, err)
	}
	got, err = NextStatus("active", "inactive", false, false)
	if err != nil || got != "inactive" {
		t.Fatalf("toggle: %s %v", got, err)
	}
	if _, err = NextStatus("active", "blocked", false, false); err == nil {
		t.Fatal("block without permission")
	}
	if _, err = NextStatus("blocked", "active", false, false); err == nil {
		t.Fatal("unblock without permission")
	}
}
