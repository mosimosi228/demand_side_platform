package campaignstore

import (
	"testing"

	"ad-network/demand/internal/app/service/media"
)

func TestResolveOrSkipWithoutCDN(t *testing.T) {
	media.Init(nil)
	if _, ok := resolveOrSkip("cdn://creatives/x.png"); ok {
		t.Fatal("cdn key without store")
	}
	got, ok := resolveOrSkip("https://cdn.example/a.png")
	if !ok || got != "https://cdn.example/a.png" {
		t.Fatalf("%q %v", got, ok)
	}
	got, ok = resolveOrSkip("/media/a.png")
	if !ok || got != "/media/a.png" {
		t.Fatalf("%q %v", got, ok)
	}
}
