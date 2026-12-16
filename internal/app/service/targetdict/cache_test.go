package targetdict

import (
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
)

func TestCachedSkipsLoad(t *testing.T) {
	items.Store("country\x00USA", uint64(7))
	id, err := cached("country", "USA", func() (uint64, error) {
		t.Fatal("load")
		return 0, nil
	})
	if err != nil || id != 7 {
		t.Fatalf("id %d err %v", id, err)
	}
}

func TestCachedRemembersDenial(t *testing.T) {
	const key = "deny-once"
	t.Cleanup(func() { Forget("client", key) })
	calls := 0
	load := func() (uint64, error) {
		calls++
		return 0, domain.ErrNoBid
	}
	for range 2 {
		id, err := cached("client", key, load)
		if id != 0 || !errors.Is(err, domain.ErrNoBid) {
			t.Fatalf("id %d err %v", id, err)
		}
	}
	if calls != 1 {
		t.Fatalf("loads %d", calls)
	}
	Forget("client", key)
	if _, err := cached("client", key, load); !errors.Is(err, domain.ErrNoBid) {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("loads after forget %d", calls)
	}
}

func TestCachedSkipsDatabaseError(t *testing.T) {
	const key = "db-down"
	t.Cleanup(func() { Forget("client", key) })
	calls := 0
	load := func() (uint64, error) {
		calls++
		return 0, errors.New("db down")
	}
	for range 2 {
		if _, err := cached("client", key, load); err == nil || errors.Is(err, domain.ErrNoBid) {
			t.Fatal(err)
		}
	}
	if calls != 2 {
		t.Fatalf("loads %d", calls)
	}
	if Held("client", key) {
		t.Fatal("database error was cached")
	}
}

func TestCachedSkipsEmpty(t *testing.T) {
	id, err := cached("isp", "", func() (uint64, error) {
		t.Fatal("load")
		return 0, nil
	})
	if err != nil || id != 0 {
		t.Fatalf("id %d err %v", id, err)
	}
}
