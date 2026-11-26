package budget

import (
	"strings"
	"testing"

	"github.com/google/uuid"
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

func TestBuildNotices(t *testing.T) {
	cr := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	n := BuildNotices("https://dsp.example", "http://a:9", Key{ID: "bid-1"}, cr)
	if !strings.HasPrefix(n.Win, "https://dsp.example/budget/win?") || !strings.Contains(n.Win, "id=bid-1") || strings.Contains(n.Win, "imp=") {
		t.Fatalf("win %s", n.Win)
	}
	if !strings.Contains(n.Win, "s=") || !strings.Contains(n.Loss, "/budget/loss") {
		t.Fatalf("s %s", n.Win)
	}
	if n.Click == n.Win || !strings.Contains(n.Click, "cr=") || !strings.Contains(n.Open, "/budget/open") {
		t.Fatalf("click %+v", n)
	}
	if !strings.Contains(n.ClickPing, "ping=1") {
		t.Fatalf("ping %s", n.ClickPing)
	}
}

func TestBuildNoticesEmpty(t *testing.T) {
	n := BuildNotices("", "http://a:9", Key{ID: "x"}, uuid.New())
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

func TestForwardURLHop(t *testing.T) {
	u, ok := ForwardURL("http://owner:8", "/budget/loss", "id=r&s=http://owner:8")
	if !ok || u == "" {
		t.Fatal("fwd")
	}
	if _, ok := ForwardURL("http://owner:8", "/budget/loss", "id=r&hop=1"); ok {
		t.Fatal("second")
	}
	if _, ok := ForwardURL("", "/budget/loss", "id=r"); ok {
		t.Fatal("empty")
	}
}
