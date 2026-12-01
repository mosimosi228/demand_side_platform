package campaignlist

import (
	"net/netip"
	"testing"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
)

func TestWhitelistRequiresEveryType(t *testing.T) {
	Replace(nil)
	Set(7, map[domain.ListType][]string{
		domain.ListSite: {"site-a", "site-b"},
		domain.ListSpot: {"spot-1"},
	}, nil)
	traffic := bidrequest.Traffic{SiteID: "site-b", SpotID: "spot-1"}

	if bits := Allow([]uint32{7}, traffic, domain.Source{}); len(bits) != 1 {
		t.Fatalf("kept %#v", bits)
	}

	traffic.SpotID = ""

	if bits := Allow([]uint32{7}, traffic, domain.Source{}); len(bits) != 0 {
		t.Fatalf("spot missing kept %#v", bits)
	}
}

func TestBlacklistWinsOverWhitelist(t *testing.T) {
	Replace(nil)
	Set(3, map[domain.ListType][]string{
		domain.ListDomain: {"Example.com"},
	}, map[domain.ListType][]string{
		domain.ListDomain: {"example.com"},
	})
	traffic := bidrequest.Traffic{Domain: "example.com"}
	kept := Allow([]uint32{3}, traffic, domain.Source{})
	kept = Deny(kept, traffic, domain.Source{})

	if len(kept) != 0 {
		t.Fatalf("kept %#v", kept)
	}
}

func TestIPFamilyDoesNotCross(t *testing.T) {
	Replace(nil)
	Set(1, map[domain.ListType][]string{
		domain.ListIP: {"10.0.0.0/8"},
	}, nil)
	addr, err := netip.ParseAddr("2001:db8::1")

	if err != nil {
		t.Fatal(err)
	}

	traffic := bidrequest.Traffic{IP: addr, HasIP: true}

	if bits := Allow([]uint32{1}, traffic, domain.Source{}); len(bits) != 0 {
		t.Fatalf("ipv6 kept %#v", bits)
	}
}

func TestSourceListUsesDictionaryID(t *testing.T) {
	Replace(nil)
	sourceID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	Set(4, map[domain.ListType][]string{
		domain.ListSource: {sourceID.String()},
	}, nil)

	activeSrc := domain.Source{ID: sourceID, SourceID: "s1", Status: domain.StatusActive}
	moderatedSrc := domain.Source{ID: sourceID, SourceID: "s1", Status: domain.StatusModerated}

	if bits := Allow([]uint32{4}, bidrequest.Traffic{}, activeSrc); len(bits) != 1 {
		t.Fatalf("kept %#v", bits)
	}

	if bits := Allow([]uint32{4}, bidrequest.Traffic{}, moderatedSrc); len(bits) != 0 {
		t.Fatalf("moderated source kept %#v", bits)
	}

	if bits := Allow([]uint32{4}, bidrequest.Traffic{}, domain.Source{}); len(bits) != 0 {
		t.Fatalf("missing source kept %#v", bits)
	}

	// Кампания без списка source проходит даже при отсутствующем или moderated источнике.
	if bits := Allow([]uint32{99}, bidrequest.Traffic{}, domain.Source{}); len(bits) != 1 {
		t.Fatalf("campaign without source list dropped: %#v", bits)
	}

	// Блеклист снимает источник даже на модерации.
	Set(5, nil, map[domain.ListType][]string{
		domain.ListSource: {sourceID.String()},
	})
	if bits := Deny([]uint32{5}, bidrequest.Traffic{}, moderatedSrc); len(bits) != 0 {
		t.Fatalf("blacklisted source kept %#v", bits)
	}
}

func TestBundleListSkipsInWebAndMatchesInApp(t *testing.T) {
	Replace(nil)
	Set(8, map[domain.ListType][]string{
		domain.ListBundle: {"com.example.app"},
	}, nil)

	if bits := Allow([]uint32{8}, bidrequest.Traffic{}, domain.Source{}); len(bits) != 1 {
		t.Fatalf("in-web skipped bundle whitelist: %#v", bits)
	}

	if bits := Allow([]uint32{8}, bidrequest.Traffic{Bundle: "com.other.app"}, domain.Source{}); len(bits) != 0 {
		t.Fatalf("wrong bundle kept: %#v", bits)
	}

	if bits := Allow([]uint32{8}, bidrequest.Traffic{Bundle: "com.example.app"}, domain.Source{}); len(bits) != 1 {
		t.Fatalf("matching bundle dropped: %#v", bits)
	}

	Set(9, nil, map[domain.ListType][]string{
		domain.ListBundle: {"com.blocked.app"},
	})
	if bits := Deny([]uint32{9}, bidrequest.Traffic{}, domain.Source{}); len(bits) != 1 {
		t.Fatalf("in-web hit empty bundle blacklist: %#v", bits)
	}
	if bits := Deny([]uint32{9}, bidrequest.Traffic{Bundle: "com.blocked.app"}, domain.Source{}); len(bits) != 0 {
		t.Fatal(bits)
	}
}

func TestKeywordNeedsOneWord(t *testing.T) {
	Set(11, map[domain.ListType][]string{
		domain.ListKeyword: {"Sport", "news"},
	}, map[domain.ListType][]string{
		domain.ListKeyword: {"casino"},
	})
	pass := bidrequest.Traffic{Keywords: []string{"news"}}
	if bits := Deny(Allow([]uint32{11}, pass, domain.Source{}), pass, domain.Source{}); len(bits) != 1 {
		t.Fatal(bits)
	}
	miss := bidrequest.Traffic{Keywords: []string{"weather"}}
	if bits := Allow([]uint32{11}, miss, domain.Source{}); len(bits) != 0 {
		t.Fatal(bits)
	}
	empty := bidrequest.Traffic{}
	if bits := Allow([]uint32{11}, empty, domain.Source{}); len(bits) != 0 {
		t.Fatal(bits)
	}
	blocked := bidrequest.Traffic{Keywords: []string{"casino", "sport"}}
	if bits := Deny(Allow([]uint32{11}, blocked, domain.Source{}), blocked, domain.Source{}); len(bits) != 0 {
		t.Fatal(bits)
	}
	quiet := bidrequest.Traffic{Keywords: []string{"sport"}}
	Set(12, nil, map[domain.ListType][]string{domain.ListKeyword: {"casino"}})
	if bits := Deny([]uint32{12}, quiet, domain.Source{}); len(bits) != 1 {
		t.Fatal(bits)
	}
}
