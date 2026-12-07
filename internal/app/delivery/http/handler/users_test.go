package handler

import "testing"

func TestUserListAllowed(t *testing.T) {
	if userListAllowed(false, false, false, false) {
		t.Fatal("empty")
	}
	if !userListAllowed(true, false, false, false) {
		t.Fatal("see")
	}
	if !userListAllowed(false, true, false, false) {
		t.Fatal("update")
	}
	if !userListAllowed(false, false, true, false) {
		t.Fatal("auction")
	}
	if !userListAllowed(false, false, false, true) {
		t.Fatal("finance")
	}
}
