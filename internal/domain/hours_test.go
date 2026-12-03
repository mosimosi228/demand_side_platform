package domain

import "testing"

func TestParseHours(t *testing.T) {
	if _, err := ParseHours("1"); err == nil {
		t.Fatal("short")
	}
	if _, err := ParseHours(repeatHours(169, '1')); err == nil {
		t.Fatal("long")
	}
	bad := []byte(repeatHours(168, '1'))
	bad[3] = '2'
	if _, err := ParseHours(string(bad)); err == nil {
		t.Fatal("char")
	}

	raw := []byte(repeatHours(168, '0'))
	raw[0] = '1'
	raw[26] = '1'
	h, err := ParseHours(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	if !h.Allows(0, 0) {
		t.Fatal("monday 00:00")
	}
	if !h.Allows(1, 2) {
		t.Fatal("tuesday 02:00")
	}
	if h.Allows(0, 1) || h.Allows(1, 1) {
		t.Fatal("neighbours")
	}
	if h.String() != string(raw) {
		t.Fatal("roundtrip")
	}
}

func TestHoursAllows(t *testing.T) {
	raw := []byte(repeatHours(168, '0'))
	for _, hour := range []int{9, 10, 11} {
		raw[hour] = '1'
	}
	raw[24+14] = '1'
	raw[24+15] = '1'
	h, err := ParseHours(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, hour := range []int{9, 10, 11} {
		if !h.Allows(0, hour) {
			t.Fatalf("monday %d", hour)
		}
	}
	if h.Allows(0, 8) || h.Allows(0, 12) {
		t.Fatal("monday outside")
	}
	if !h.Allows(1, 14) || !h.Allows(1, 15) || h.Allows(1, 13) {
		t.Fatal("tuesday")
	}
	if h.Count() != 5 {
		t.Fatalf("count %d", h.Count())
	}

	zeros, err := ParseHours(repeatHours(168, '0'))
	if err != nil || zeros.Count() != 0 || zeros.Allows(3, 12) {
		t.Fatal("zeros")
	}
	ones := AllHours()
	if ones.Count() != 168 || !ones.Allows(6, 23) {
		t.Fatal("ones")
	}
	if ones.Allows(-1, 0) || ones.Allows(0, 24) {
		t.Fatal("range")
	}
}

func TestHoursShift(t *testing.T) {
	raw := []byte(repeatHours(168, '0'))
	raw[10] = '1'
	h, err := ParseHours(string(raw))
	if err != nil {
		t.Fatal(err)
	}
	fwd := h.Shift(7)
	if !fwd.Allows(0, 17) || fwd.Allows(0, 10) || fwd.Count() != 1 {
		t.Fatalf("moscow to vladivostok: %s", fwd.String())
	}
	back := fwd.Shift(-7)
	if !back.Allows(0, 10) || back.Count() != 1 {
		t.Fatal("back")
	}
	if h.Shift(0).String() != h.String() {
		t.Fatal("zero")
	}

	sunday := []byte(repeatHours(168, '0'))
	sunday[6*24+22] = '1'
	wrap, err := ParseHours(string(sunday))
	if err != nil {
		t.Fatal(err)
	}
	next := wrap.Shift(7)
	if !next.Allows(0, 5) || next.Allows(6, 22) {
		t.Fatalf("week wrap: %s", next.String())
	}
}

func repeatHours(n int, c byte) string {
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = c
	}
	return string(buf)
}
