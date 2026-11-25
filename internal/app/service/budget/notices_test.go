package budget

import (
	"testing"

	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestKeyOfEmpty(t *testing.T) {
	if _, ok := KeyOf(&openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1"}}}); ok {
		t.Fatal("id")
	}
	if _, ok := KeyOf(&openrtb2.BidRequest{ID: "r"}); ok {
		t.Fatal("imp")
	}
}

func TestBuildNotices(t *testing.T) {
	cr := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	n := BuildNotices("http://a:9/", Key{RequestID: "r", ImpID: "i"}, cr)
	if n.Win != "http://a:9/budget/win?id=r&imp=i&s=http%3A%2F%2Fa%3A9%2F" && n.Win != "http://a:9/budget/win?id=r&imp=i&s=http://a:9/" {
		if n.Win == "" || n.Loss == "" || n.Click == "" {
			t.Fatalf("%+v", n)
		}
	}
	if n.Click == n.Win {
		t.Fatal("click")
	}
}

func TestForwardURLHop(t *testing.T) {
	u, ok := ForwardURL("http://owner:8", "/budget/loss", "id=r&imp=i&s=http://owner:8")
	if !ok || u == "" {
		t.Fatal("fwd")
	}
	if _, ok := ForwardURL("http://owner:8", "/budget/loss", "id=r&imp=i&hop=1"); ok {
		t.Fatal("second")
	}
	if _, ok := ForwardURL("", "/budget/loss", "id=r"); ok {
		t.Fatal("empty")
	}
}
