package budget

import "testing"

func TestParseSettingsRequiresPublic(t *testing.T) {
	if _, err := ParseSettings(0, "", "", "", "", "http://127.0.0.1:2211", ""); err == nil {
		t.Fatal("public")
	}
}

func TestParseSettingsRequiresAdvertise(t *testing.T) {
	if _, err := ParseSettings(0, "", "", "", "", "", "https://dsp.example"); err == nil {
		t.Fatal("advertise")
	}
}

func TestPublicOriginUsesConfiguredScheme(t *testing.T) {
	prev := Current()
	t.Cleanup(func() { Set(prev) })
	Set(New(Settings{PublicScheme: "http", PublicHost: "127.0.0.1:2211"}, nil))
	if PublicOrigin() != "http://127.0.0.1:2211" {
		t.Fatal(PublicOrigin())
	}
}

func TestParseSettingsStoresPublicHost(t *testing.T) {
	s, err := ParseSettings(0, "", "", "", "", "http://127.0.0.1:2211", "https://dsp.example:8443")
	if err != nil {
		t.Fatal(err)
	}
	if s.PublicHost != "dsp.example:8443" || s.PublicScheme != "https" {
		t.Fatalf("host %q scheme %q", s.PublicHost, s.PublicScheme)
	}
	if s.Advertise != "http://127.0.0.1:2211" {
		t.Fatalf("advertise %q", s.Advertise)
	}
}

func TestParseSettingsHTTPScheme(t *testing.T) {
	s, err := ParseSettings(0, "", "", "", "", "http://127.0.0.1:2211", "http://127.0.0.1:2211")
	if err != nil {
		t.Fatal(err)
	}
	if s.PublicScheme != "http" || s.PublicHost != "127.0.0.1:2211" {
		t.Fatalf("%+v", s)
	}
}

func TestParseSettingsRejectsPath(t *testing.T) {
	if _, err := ParseSettings(0, "", "", "", "", "http://127.0.0.1:2211/x", "https://dsp.example"); err == nil {
		t.Fatal("path")
	}
}

func TestParseSettingsSameHostPortOK(t *testing.T) {
	s, err := ParseSettings(0, "", "", "", "", "http://dsp.example:443", "https://dsp.example:443")
	if err != nil {
		t.Fatal(err)
	}
	if s.PublicHost != "dsp.example:443" || s.Advertise != "http://dsp.example:443" {
		t.Fatalf("%+v", s)
	}
}
