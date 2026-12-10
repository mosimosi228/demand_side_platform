package ratelimit

import (
	"testing"

	"github.com/google/uuid"
)

func TestAllowPerAuction(t *testing.T) {
	id := uuid.New()
	t.Cleanup(func() { Forget(id) })
	if !Allow(id, 0, 60) || !Allow(uuid.Nil, 1, 60) {
		t.Fatal("off")
	}
	if !Allow(id, 1, 60) {
		t.Fatal("first")
	}
	if Allow(id, 1, 60) {
		t.Fatal("second")
	}
	Forget(id)
	if !Allow(id, 1, 60) {
		t.Fatal("after forget")
	}
}
