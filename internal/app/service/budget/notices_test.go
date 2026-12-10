package budget

import (
	"net/url"
	"strings"
	"testing"

	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestPublicBaseSecure(t *testing.T) {
	host := "dsp.example"
	if PublicBase(host, nil) != "https://dsp.example" {
		t.Fatal("nil")
	}
	if PublicBase(host, &openrtb2.BidRequest{}) != "https://dsp.example" {
		t.Fatal("no imp")
	}
	one := int8(1)
	zero := int8(0)
	other := int8(2)
	if PublicBase(host, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Secure: &one}}}) != "https://dsp.example" {
		t.Fatal("1")
	}
	if PublicBase(host, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Secure: &zero}}}) != "http://dsp.example" {
		t.Fatal("0")
	}
	if PublicBase(host, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Secure: &other}}}) != "http://dsp.example" {
		t.Fatal("other")
	}
	if PublicBase(host, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Secure: nil}}}) != "https://dsp.example" {
		t.Fatal("ptr nil")
	}
}

func TestBuildNoticesPaths(t *testing.T) {
	n := BuildNotices("https://dsp.example", Key{ID: "bid-1"})
	for _, pair := range []struct {
		got  string
		want string
	}{
		{n.Win, "/bid/win"},
		{n.Loss, "/bid/loss"},
		{n.Show, "/bid/show"},
		{n.Click, "/bid/click"},
		{n.Direct, "/bid/direct"},
	} {
		if !strings.Contains(pair.got, pair.want) || strings.Contains(pair.got, "/budget/") {
			t.Fatalf("%s %s", pair.want, pair.got)
		}
	}
}

func TestBuildNoticesQuery(t *testing.T) {
	n := BuildNotices("https://dsp.example", Key{ID: "bid-1"})
	for _, raw := range []string{n.Win, n.Loss, n.Show, n.Click, n.Direct} {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		if q.Get("id") != "bid-1" {
			t.Fatalf("id %s", raw)
		}
		if q.Get("s") != "" || q.Get("cr") != "" || q.Get("hop") != "" {
			t.Fatalf("extra %s", raw)
		}
		if len(q) != 1 {
			t.Fatalf("keys %s %v", raw, q)
		}
	}
}

func TestBuildNoticesClickPing(t *testing.T) {
	n := BuildNotices("https://dsp.example", Key{ID: "bid-1"})
	if !strings.Contains(n.ClickPing, "/bid/track/click") || strings.Contains(n.ClickPing, "ping=") {
		t.Fatalf("track %s", n.ClickPing)
	}
	if strings.Contains(n.Click, "/bid/track/") || strings.Contains(n.Click, "ping=") {
		t.Fatal("track on click")
	}
}

func TestBuildNoticesDirect(t *testing.T) {
	n := BuildNotices("https://dsp.example", Key{ID: "bid-1"})
	if !strings.Contains(n.Direct, "/bid/direct?") || n.Direct == "" {
		t.Fatalf("direct %s", n.Direct)
	}
}

func TestBuildNoticesNoHop(t *testing.T) {
	n := BuildNotices("https://dsp.example", Key{ID: "bid-1"})
	blob := n.Win + n.Loss + n.Show + n.Click + n.ClickPing + n.Direct
	if strings.Contains(blob, "hop=") {
		t.Fatalf("hop %s", blob)
	}
}

func TestBuildNoticesEmpty(t *testing.T) {
	n := BuildNotices("", Key{ID: "x"})
	if n.Win != "" {
		t.Fatalf("%+v", n)
	}
}

func TestAbsMedia(t *testing.T) {
	base := "https://dsp.example"
	got := AbsMedia(base, "http://localhost/media/banner.jpg?x=1")
	if got != "https://dsp.example/media/banner.jpg?x=1" {
		t.Fatalf("%s", got)
	}
	if AbsMedia(base, "/media/clip.mp4") != "https://dsp.example/media/clip.mp4" {
		t.Fatal("rel")
	}
	land := "https://offer.example/go"
	if AbsMedia(base, land) != land {
		t.Fatal("foreign")
	}
	if AbsMedia("", "/media/x") != "/media/x" {
		t.Fatal("empty base")
	}
}
