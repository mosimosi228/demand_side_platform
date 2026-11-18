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

	if bits := Allow([]uint32{7}, traffic, uuid.Nil); len(bits) != 1 {
		t.Fatalf("kept %#v", bits)
	}

	traffic.SpotID = ""

	if bits := Allow([]uint32{7}, traffic, uuid.Nil); len(bits) != 0 {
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
	kept := Allow([]uint32{3}, traffic, uuid.Nil)
	kept = Deny(kept, traffic, uuid.Nil)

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

	if bits := Allow([]uint32{1}, traffic, uuid.Nil); len(bits) != 0 {
		t.Fatalf("ipv6 kept %#v", bits)
	}
}

func TestSourceListUsesDictionaryID(t *testing.T) {
	Replace(nil)
	sourceID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	Set(4, map[domain.ListType][]string{
		domain.ListSource: {sourceID.String()},
	}, nil)

	if bits := Allow([]uint32{4}, bidrequest.Traffic{}, sourceID); len(bits) != 1 {
		t.Fatalf("kept %#v", bits)
	}

	if bits := Allow([]uint32{4}, bidrequest.Traffic{}, uuid.Nil); len(bits) != 0 {
		t.Fatalf("missing source kept %#v", bits)
	}
}
