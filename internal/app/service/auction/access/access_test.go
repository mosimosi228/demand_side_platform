package access

import "testing"

func TestAllowed(t *testing.T) {
	cases := []struct {
		isPrivate, canUpdate, linked, want bool
	}{
		{false, false, false, true},
		{false, true, false, true},
		{true, true, false, true},
		{true, false, true, true},
		{true, false, false, false},
	}
	for _, tc := range cases {
		if got := Allowed(tc.isPrivate, tc.canUpdate, tc.linked); got != tc.want {
			t.Fatalf("Allowed(%v,%v,%v)=%v want %v", tc.isPrivate, tc.canUpdate, tc.linked, got, tc.want)
		}
	}
}
