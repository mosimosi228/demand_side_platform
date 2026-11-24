package domain

import "testing"

func TestCompressIPLines(t *testing.T) {
	got, err := CompressIPLines([]string{"фывфы"})
	if err == nil || got != nil {
		t.Fatalf("garbage: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"1.2.3.4"})
	if err != nil || len(got) != 1 || got[0] != "1.2.3.4/32" {
		t.Fatalf("single: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"10.1.2.3/8"})
	if err != nil || len(got) != 1 || got[0] != "10.0.0.0/8" {
		t.Fatalf("masked: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"1.2.3.0-1.2.3.255"})
	if err != nil || len(got) != 1 || got[0] != "1.2.3.0/24" {
		t.Fatalf("range: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"10.0.0.0/25", "10.0.0.128/25"})
	if err != nil || len(got) != 1 || got[0] != "10.0.0.0/24" {
		t.Fatalf("adjacent: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"1.2.3.0/24", "1.2.3.10"})
	if err != nil || len(got) != 1 || got[0] != "1.2.3.0/24" {
		t.Fatalf("overlap: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"1.2.3.0-1.2.3.10"})
	want := []string{"1.2.3.0/29", "1.2.3.8/31", "1.2.3.10/32"}
	if err != nil || len(got) != len(want) {
		t.Fatalf("split: %#v %v", got, err)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("split: %#v", got)
		}
	}

	got, err = CompressIPLines([]string{"10.0.0.1", "10.0.0.2"})
	if err != nil || len(got) != 2 || got[0] != "10.0.0.1/32" || got[1] != "10.0.0.2/32" {
		t.Fatalf("unaligned: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"0.0.0.0-255.255.255.255"})
	if err != nil || len(got) != 1 || got[0] != "0.0.0.0/0" {
		t.Fatalf("all v4: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"  ", "1.2.3.4", "1.2.3.4"})
	if err != nil || len(got) != 1 || got[0] != "1.2.3.4/32" {
		t.Fatalf("dup: %#v %v", got, err)
	}

	if _, err = CompressIPLines([]string{"1.2.3.5-1.2.3.1"}); err == nil {
		t.Fatal("inverted range")
	}
	if _, err = CompressIPLines([]string{"1.2.3.4/33"}); err == nil {
		t.Fatal("bad prefix")
	}

	got, err = CompressIPLines([]string{"2001:db8::1", "10.0.0.0/8"})
	if err != nil || len(got) != 2 || got[0] != "10.0.0.0/8" || got[1] != "2001:db8::1/128" {
		t.Fatalf("families: %#v %v", got, err)
	}

	got, err = CompressIPLines([]string{"2001:db8::/127"})
	if err != nil || len(got) != 1 || got[0] != "2001:db8::/127" {
		t.Fatalf("v6 prefix: %#v %v", got, err)
	}
}
