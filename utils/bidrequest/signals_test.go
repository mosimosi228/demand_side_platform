package bidrequest

import (
	"testing"

	"github.com/prebid/openrtb/v20/adcom1"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestSignalsOf(t *testing.T) {
	mobile := adcom1.Connection4G
	got := SignalsOf(&openrtb2.BidRequest{
		Device: &openrtb2.Device{
			Geo:            &openrtb2.Geo{Country: "usa"},
			Make:           "Samsung",
			Model:          "A10",
			OS:             "Android",
			Language:       "EN",
			Carrier:        "MTS",
			IP:             "2001:db8::1",
			DeviceType:     adcom1.DevicePhone,
			ConnectionType: &mobile,
			Ext:            []byte(`{"isp":" Rostelecom "}`),
			SUA: &openrtb2.UserAgent{
				Browsers: []openrtb2.BrandVersion{
					{Brand: "Not.A/Brand", Version: []string{"99"}},
					{Brand: "Chrome", Version: []string{"120", "0"}},
				},
			},
		},
	})
	if got.Country != "USA" || got.ISP != "Rostelecom" || got.Carrier != "MTS" || got.OS != "Android" {
		t.Fatalf("geo %#v", got)
	}
	if got.Browser != "Chrome" || got.BrowserVersion != "120.0" || got.Model != "Samsung A10" || got.Language != "en" {
		t.Fatalf("client %#v", got)
	}
	if !got.IsMobile || !got.IsIPv6 || got.DeviceType != 4 {
		t.Fatalf("flags %#v", got)
	}
}

func TestSignalsWifiDropsCarrier(t *testing.T) {
	wifi := adcom1.ConnectionWIFI
	got := SignalsOf(&openrtb2.BidRequest{
		Device: &openrtb2.Device{
			Geo:            &openrtb2.Geo{Country: "US"},
			Carrier:        "MTS",
			ConnectionType: &wifi,
			Ext:            []byte(`{"isp":"Hetzner"}`),
		},
	})
	if got.IsMobile || got.Carrier != "" || got.ISP != "Hetzner" || got.Country != "US" {
		t.Fatalf("%#v", got)
	}
}

func TestSignalsEmptyISPStaysEmpty(t *testing.T) {
	mobile := adcom1.ConnectionCellular
	got := SignalsOf(&openrtb2.BidRequest{
		Device: &openrtb2.Device{
			Geo:            &openrtb2.Geo{Country: "DE"},
			Carrier:        "O2",
			ConnectionType: &mobile,
		},
	})
	if got.ISP != "" || !got.IsMobile || got.Carrier != "O2" {
		t.Fatalf("%#v", got)
	}
}
