package ctr

import "testing"

func TestSmooth(t *testing.T) {
	if got := Smooth(0, 0); got != 0.01 {
		t.Fatalf("empty %v", got)
	}
	if got := Smooth(0, 100); got != 1.0/200 {
		t.Fatalf("no clicks %v", got)
	}
	if got := Smooth(10, 100); got != 11.0/200 {
		t.Fatalf("clicks %v", got)
	}
}
