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

func TestVersionKey(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{raw: "18.5.1", want: "18.5"},
		{raw: "18_5_2", want: "18.5"},
		{raw: "18-5-3", want: "18.5"},
		{raw: "v18.5.4", want: "18.5"},
		{raw: "14", want: "14"},
		{raw: "18.7", want: "18.7"},
		{raw: "18.07.1", want: "18.07"},
		{raw: "10.0.19041", want: "10.0"},
		{raw: "131.0.6778.135", want: "131.0"},
		{raw: "18.7b.1", want: "18.7"},
		{raw: "18.7.6b", want: "18.7"},
		{raw: " 18.7.6 ", want: "18.7"},
		{raw: "18..07", want: "18.07"},
		{raw: "", want: ""},
		{raw: "---", want: ""},
		{raw: "abc", want: ""},
		{raw: "v", want: ""},
	}
	for _, tc := range cases {
		if got := versionKey(tc.raw); got != tc.want {
			t.Fatalf("%q → %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestSignalsCutsOSAndBrowserVersion(t *testing.T) {
	got := SignalsOf(&openrtb2.BidRequest{
		Device: &openrtb2.Device{
			UA:  "Mozilla/5.0 Version/26.0 Mobile Safari/604.1",
			OSV: "18.7.6",
			SUA: &openrtb2.UserAgent{
				Browsers: []openrtb2.BrandVersion{
					{Brand: "Chrome", Version: []string{"131", "0", "6778", "135"}},
				},
			},
		},
	})
	if got.OSV != "18.7" || got.Browser != "Chrome" || got.BrowserVersion != "131.0" {
		t.Fatalf("%#v", got)
	}
}

func TestSignalsEmptyVersionStaysEmpty(t *testing.T) {
	got := SignalsOf(&openrtb2.BidRequest{
		Device: &openrtb2.Device{
			OSV: "---",
			SUA: &openrtb2.UserAgent{
				Browsers: []openrtb2.BrandVersion{
					{Brand: "Safari", Version: []string{"abc"}},
				},
			},
		},
	})
	if got.OSV != "" || got.Browser != "Safari" || got.BrowserVersion != "" {
		t.Fatalf("%#v", got)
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
