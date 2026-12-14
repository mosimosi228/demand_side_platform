package media

import (
	"context"
	"testing"
)

func TestKeyOfAndRef(t *testing.T) {
	key, ok := KeyOf(" cdn://creatives/abc.png ")
	if !ok || key != "creatives/abc.png" {
		t.Fatalf("%q %v", key, ok)
	}
	if _, ok = KeyOf("https://cdn.example/creatives/a.png"); ok {
		t.Fatal("http")
	}
	if _, ok = KeyOf("cdn://"); ok {
		t.Fatal("empty key")
	}
	if Ref("creatives/x.mp4") != "cdn://creatives/x.mp4" {
		t.Fatal(Ref("creatives/x.mp4"))
	}
}

func TestResolveWithoutStore(t *testing.T) {
	Init(nil)
	got, ok := Resolve("https://example/a.png")
	if !ok || got != "https://example/a.png" {
		t.Fatalf("%q %v", got, ok)
	}
	got, ok = Resolve("/media/a.png")
	if !ok || got != "/media/a.png" {
		t.Fatalf("%q %v", got, ok)
	}
	if _, ok = Resolve("cdn://creatives/a.png"); ok {
		t.Fatal("cdn key")
	}
	if Enabled() || PublicBase() != "" {
		t.Fatal("store")
	}
}

func TestIsUploadVideo(t *testing.T) {
	Init(nil)
	SetPublicBase("https://cdn.example.com/")
	t.Cleanup(func() { SetPublicBase("") })
	if PublicBase() != "https://cdn.example.com" {
		t.Fatal(PublicBase())
	}
	cases := []struct {
		raw  string
		want bool
	}{
		{"http://localhost/media/clip.mp4", true},
		{"https://dsp.example/media/clip.webm?x=1", true},
		{"cdn://creatives/x.mp4", true},
		{"cdn://creatives/x.webm", true},
		{"cdn://creatives/x.xml", false},
		{"https://cdn.example.com/creatives/clip.mp4", true},
		{"https://cdn.example.com/creatives/clip.xml", false},
		{"https://other.example/creatives/clip.mp4", false},
		{"https://ssp.example/vast.xml", false},
		{"", false},
	}
	for _, c := range cases {
		if got := IsUploadVideo(c.raw); got != c.want {
			t.Fatalf("%q got %v want %v", c.raw, got, c.want)
		}
	}
}

func TestStoreWithoutCDN(t *testing.T) {
	Init(nil)
	if _, err := Store(context.Background(), "a.png", "nope", "image/png"); err == nil {
		t.Fatal("expected error")
	}
}
