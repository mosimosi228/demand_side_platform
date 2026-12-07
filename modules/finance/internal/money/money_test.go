package money

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		raw  string
		want int64
	}{
		{"0", 0},
		{"1", 1_000_000},
		{"1.25", 1_250_000},
		{"0.003", 3_000},
		{"0.000001", 1},
		{"1.2500004", 1_250_000},
		{"1.2500005", 1_250_001},
		{"0.9999995", 1_000_000},
	}
	for _, tc := range cases {
		got, err := Parse(tc.raw)
		if err != nil || got != tc.want {
			t.Fatalf("%s -> %d %v", tc.raw, got, err)
		}
	}
}

func TestParseNegative(t *testing.T) {
	if _, err := Parse("-1"); err == nil {
		t.Fatal("negative")
	}
	if _, err := Parse("-0.001"); err == nil {
		t.Fatal("negative fraction")
	}
}

func TestParseRejects(t *testing.T) {
	for _, raw := range []string{"", "abc", "1.2.3", "1e2"} {
		if _, err := Parse(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

func TestFormatRoundTrip(t *testing.T) {
	got, err := Parse(Format(1_250_001))
	if err != nil || got != 1_250_001 {
		t.Fatalf("%d %v", got, err)
	}
	if Format(3_000) != "0.003000" {
		t.Fatalf("%s", Format(3_000))
	}
}

func TestDollars(t *testing.T) {
	if Dollars(0) != "0.000$" {
		t.Fatalf("%s", Dollars(0))
	}
	if Dollars(1_250_000) != "1.250$" {
		t.Fatalf("%s", Dollars(1_250_000))
	}
	if Dollars(3_000) != "0.003$" {
		t.Fatalf("%s", Dollars(3_000))
	}
}
