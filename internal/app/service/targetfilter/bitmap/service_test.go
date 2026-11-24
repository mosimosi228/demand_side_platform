package targetfilter

import (
	"reflect"
	"testing"

	"ad-network/demand/internal/domain"
)

func TestMatchVideoExample(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init(
		[]domain.CampaignBit{
			{BitID: 0, Format: "video"}, // A: RU, ipv6 открыт
			{BitID: 1, Format: "video"}, // B: RU, только IPv6
			{BitID: 2, Format: "video"}, // C: без таргетов
			{BitID: 3, Format: "video"}, // D: US, только IPv4
			{BitID: 4, Format: "video"}, // E: исключить IPv6
		},
		[]domain.CampaignTarget{
			{BitID: 0, Dimension: "country", TargetFlag: 100},
			{BitID: 1, Dimension: "country", TargetFlag: 100},
			{BitID: 1, Dimension: "is_ipv6", TargetFlag: 1},
			{BitID: 3, Dimension: "country", TargetFlag: 200},
			{BitID: 3, Dimension: "is_ipv6", TargetFlag: 0},
			{BitID: 4, Dimension: "is_ipv6", TargetFlag: 1, IsExclude: true},
		},
	)

	tests := []struct {
		name string
		req  domain.VideoBidRequestFacts
		want []uint32
	}{
		{
			name: "ru ipv4",
			req:  domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 100, IsIPv6: false}},
			want: []uint32{0, 2, 4},
		},
		{
			name: "ru ipv6",
			req:  domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 100, IsIPv6: true}},
			want: []uint32{0, 1, 2},
		},
		{
			name: "unknown country ipv4",
			req:  domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 300, IsIPv6: false}},
			want: []uint32{2, 4},
		},
		{
			name: "us ipv4",
			req:  domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 200, IsIPv6: false}},
			want: []uint32{2, 3, 4},
		},
		{
			name: "missing country ipv4",
			req:  domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: false}},
			want: []uint32{2, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filter.Video.Match(tt.req)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Match() = %v, want %v", got, tt.want)
			}
		})
	}

	if got := filter.Display.Match(domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 100}}); len(got) != 0 {
		t.Fatalf("display Match() = %v, want none", got)
	}
}

func TestBothBooleanFlags(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init(
		[]domain.CampaignBit{{BitID: 7, Format: "display"}},
		[]domain.CampaignTarget{
			{BitID: 7, Dimension: "is_ipv6", TargetFlag: 0},
			{BitID: 7, Dimension: "is_ipv6", TargetFlag: 1},
		},
	)

	for _, ipv6 := range []bool{false, true} {
		got := filter.Display.Match(domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: ipv6}})
		if !reflect.DeepEqual(got, []uint32{7}) {
			t.Fatalf("ipv6 %v: Match() = %v, want [7]", ipv6, got)
		}
	}
}

func TestMatchInApp(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init(
		[]domain.CampaignBit{
			{BitID: 1, Format: "display"},
			{BitID: 2, Format: "display"},
			{BitID: 3, Format: "display"},
		},
		[]domain.CampaignTarget{
			{BitID: 1, Dimension: "is_in_app", TargetFlag: 1},
			{BitID: 2, Dimension: "is_in_app", TargetFlag: 0},
		},
	)
	inApp := filter.Display.Match(domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsInApp: true}})
	if !reflect.DeepEqual(inApp, []uint32{1, 3}) {
		t.Fatalf("in-app Match() = %v, want [1 3]", inApp)
	}
	inWeb := filter.Display.Match(domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsInApp: false}})
	if !reflect.DeepEqual(inWeb, []uint32{2, 3}) {
		t.Fatalf("in-web Match() = %v, want [2 3]", inWeb)
	}
}

func TestNoTargetsMatchesFormat(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init([]domain.CampaignBit{{BitID: 1, Format: "native"}, {BitID: 2, Format: "url"}}, nil)

	got := filter.Native.Match(domain.NativeBidRequestFacts{})
	if !reflect.DeepEqual(got, []uint32{1}) {
		t.Fatalf("native Match() = %v, want [1]", got)
	}
	got = filter.URL.Match(domain.URLBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: true}})
	if !reflect.DeepEqual(got, []uint32{2}) {
		t.Fatalf("url Match() = %v, want [2]", got)
	}
}

func TestExcludeWinsOverInclude(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init(
		[]domain.CampaignBit{{BitID: 1, Format: "video"}},
		[]domain.CampaignTarget{
			{BitID: 1, Dimension: "is_ipv6", TargetFlag: 1},
			{BitID: 1, Dimension: "is_ipv6", TargetFlag: 1, IsExclude: true},
		},
	)
	got := filter.Video.Match(domain.VideoBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{IsIPv6: true}})
	if len(got) != 0 {
		t.Fatalf("Match() = %v, want none", got)
	}
}

func TestFormatTargetsStayOnTheirFormat(t *testing.T) {
	var filter CampaignTargetFilter
	filter.Init(
		[]domain.CampaignBit{
			{BitID: 1, Format: "video"},
			{BitID: 2, Format: "display"},
			{BitID: 3, Format: "native"},
		},
		[]domain.CampaignTarget{
			{BitID: 1, Dimension: "placement", TargetFlag: 5},
			{BitID: 2, Dimension: "country", TargetFlag: 9},
			{BitID: 2, Dimension: "placement", TargetFlag: 5},
			{BitID: 3, Dimension: "context", TargetFlag: 4},
		},
	)

	got := filter.MatchVideo(domain.VideoBidRequestFacts{})
	if !reflect.DeepEqual(got, []uint32{1}) {
		t.Fatalf("video Match() = %v, want [1]", got)
	}
	got = filter.MatchDisplay(domain.DisplayBidRequestFacts{BidRequestFacts: domain.BidRequestFacts{Country: 9}})
	if !reflect.DeepEqual(got, []uint32{2}) {
		t.Fatalf("display Match() = %v, want [2]", got)
	}
	got = filter.MatchNative(domain.NativeBidRequestFacts{Context: 4})
	if !reflect.DeepEqual(got, []uint32{3}) {
		t.Fatalf("native Match() = %v, want [3]", got)
	}
}
