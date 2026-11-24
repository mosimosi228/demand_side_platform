package targetdict

import "testing"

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

func TestCachedSkipsEmpty(t *testing.T) {
	id, err := cached("isp", "", func() (uint64, error) {
		t.Fatal("load")
		return 0, nil
	})
	if err != nil || id != 0 {
		t.Fatalf("id %d err %v", id, err)
	}
}
