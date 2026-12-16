package bid

import (
	"testing"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/adcom1"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestExpandPrice(t *testing.T) {
	raw := "https://t.example/c?cost={cost}&cpm={cpm}&pay={payment_model}"
	got := Expand(raw, nil, 3, domain.PaymentPerShow)
	want := "https://t.example/c?cost=0.003&cpm=3&pay=per_show"
	if got != want {
		t.Fatalf("cpm 3: %s", got)
	}
	got = Expand(raw, nil, 1.5, domain.PaymentPerClick)
	want = "https://t.example/c?cost=0.0015&cpm=1.5&pay=per_click"
	if got != want {
		t.Fatalf("cpm 1.5: %s", got)
	}
}

func TestExpandEmptyAndEncoding(t *testing.T) {
	req := &openrtb2.BidRequest{
		Site: &openrtb2.Site{ID: "s 1", Domain: "Shop.Example"},
		Imp:  []openrtb2.Imp{{TagID: "spot/1"}},
		Device: &openrtb2.Device{
			UA:         "Mozilla/5.0 x",
			OS:         "iOS",
			DeviceType: adcom1.DevicePhone,
			Geo:        &openrtb2.Geo{Country: "us", Region: "CA", City: "Los Angeles"},
		},
		Source: &openrtb2.Source{Ext: []byte(`{"id":"src 9","name":"Net"}`)},
	}
	raw := "https://t.example/c?site={site_id}&spot={spot_id}&dom={domain}&b={bundle}&src={source}&c={country}&r={region}&city={city}&dt={device_type}&os={os}&ua={ua}&x={foo}"
	got := Expand(raw, req, 3, domain.PaymentPerShow)
	want := "https://t.example/c?site=s%201&spot=spot%2F1&dom=Shop.Example&b=&src=src%209&c=US&r=CA&city=Los%20Angeles&dt=4&os=iOS&ua=Mozilla%2F5.0%20x&x={foo}"
	if got != want {
		t.Fatalf("%s", got)
	}
	if Has("https://t.example/c?x={foo}") {
		t.Fatal("unknown macro must not freeze the landing")
	}
	if !Has(raw) {
		t.Fatal("known macro")
	}
	plain := "https://t.example/land"
	if Has(plain) || Expand(plain, req, 3, domain.PaymentPerShow) != plain {
		t.Fatal("plain url")
	}
}

func TestTemplateURLAllowsMacro(t *testing.T) {
	if !TemplateURL("https://t.example/c?site={site_id}&x={foo}") {
		t.Fatal("template")
	}
	if TemplateURL("not a url {site_id}") || TemplateURL("   ") {
		t.Fatal("garbage")
	}
	if !TemplateURL("https://vast.example/tag") {
		t.Fatal("plain")
	}
}
