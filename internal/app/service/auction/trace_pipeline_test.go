package auction

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/display"
	"ad-network/demand/internal/app/service/auction/pipeline/native"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/auction/pipeline/video"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/app/service/source"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/adcom1"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func restoreAllPipelines() {
	display.Reset()
	display.Add(display.CheckAuctionCategories)
	display.Add(display.CheckSource)
	display.Add(display.FilterRequestTargets)
	display.Add(display.Whitelist)
	display.Add(display.Blacklist)
	display.Add(display.FilterCampaigns)
	display.Add(display.CheckWSeat)
	display.Add(display.CheckBSeat)
	display.Add(display.CheckHours)
	display.Add(display.FilterCreatives)
	display.Add(display.FilterCPM)
	display.Add(display.Draw)
	display.Add(display.BuildBid)

	video.Reset()
	video.Add(video.CheckAuctionCategories)
	video.Add(video.CheckSource)
	video.Add(video.FilterRequestTargets)
	video.Add(video.Whitelist)
	video.Add(video.Blacklist)
	video.Add(video.FilterCampaigns)
	video.Add(video.CheckWSeat)
	video.Add(video.CheckBSeat)
	video.Add(video.CheckHours)
	video.Add(video.FilterCreatives)
	video.Add(video.FilterCPM)
	video.Add(video.Draw)
	video.Add(video.BuildBid)

	native.Reset()
	native.Add(native.CheckAuctionCategories)
	native.Add(native.CheckSource)
	native.Add(native.FilterRequestTargets)
	native.Add(native.Whitelist)
	native.Add(native.Blacklist)
	native.Add(native.FilterCampaigns)
	native.Add(native.CheckWSeat)
	native.Add(native.CheckBSeat)
	native.Add(native.CheckHours)
	native.Add(native.FilterCreatives)
	native.Add(native.FilterCPM)
	native.Add(native.Draw)
	native.Add(native.BuildBid)

	url.Reset()
	url.Add(url.CheckAuctionCategories)
	url.Add(url.CheckSource)
	url.Add(url.FilterRequestTargets)
	url.Add(url.Whitelist)
	url.Add(url.Blacklist)
	url.Add(url.FilterCampaigns)
	url.Add(url.CheckWSeat)
	url.Add(url.CheckBSeat)
	url.Add(url.CheckHours)
	url.Add(url.FilterCreatives)
	url.Add(url.FilterCPM)
	url.Add(url.Draw)
	url.Add(url.BuildBid)
}

func TestDisplayFullPipelineAndTrace(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	srcID := uuid.New()
	source.Remember(domain.Source{ID: srcID, SourceID: "src-live", Name: "Live", Status: domain.StatusActive})

	auctionID := uuid.New()
	camp1ID := uuid.New()
	camp2ID := uuid.New()
	cr1ID := uuid.New()
	cr2ID := uuid.New()

	putAuction(domain.Auction{
		ID:           auctionID,
		Format:       domain.FormatDisplay,
		Status:       domain.StatusActive,
		Floor:        0.5,
		Payment:      domain.PaymentPerShow,
		Categories:   domain.CategoryIAB24,
		CampaignBits: []uint32{10, 20},
	})

	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init(
		[]domain.CampaignBit{
			{BitID: 10, Format: "display"},
			{BitID: 20, Format: "display"},
		},
		[]domain.CampaignTarget{
			{BitID: 10, Dimension: "device_type", TargetFlag: 2, IsExclude: false}, // ПК
			{BitID: 20, Dimension: "device_type", TargetFlag: 4, IsExclude: false}, // Телефон
		},
	)
	filter.SetCampaignTargetFilter(tf)

	now := time.Now().Unix()
	campaignstore.Replace(map[uint32]domain.Campaign{
		10: {
			BitID:      10,
			ID:         camp1ID,
			OwnerID:    uuid.New(),
			Title:      "Camp 1",
			Format:     domain.FormatDisplay,
			Status:     domain.StatusActive,
			Payment:    domain.PaymentPerShow,
			Rotation:   domain.RotationWeight,
			CPM:        1.5,
			Categories: domain.CategoryIAB24,
			Display: []domain.DisplayCreative{
				{
					Creative: domain.Creative{
						ID:        cr1ID,
						Status:    domain.StatusActive,
						Weight:    10,
						Start:     now - 60,
						TargetURL: "https://example.com/click",
						Adomain:   []string{"example.com"},
					},
					Width:       300,
					Height:      250,
					ImageURL:    "http://localhost/media/banner.jpg",
					Mime:        "image/jpeg",
					RedirectURL: "https://example.com/landing",
				},
			},
		},
		20: {
			BitID:      20,
			ID:         camp2ID,
			OwnerID:    uuid.New(),
			Title:      "Camp 2",
			Format:     domain.FormatDisplay,
			Status:     domain.StatusActive,
			Payment:    domain.PaymentPerShow,
			Rotation:   domain.RotationWeight,
			CPM:        0.8,
			Categories: domain.CategoryIAB24,
			Display: []domain.DisplayCreative{
				{
					Creative: domain.Creative{ID: cr2ID, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://other.com"},
					Width:    300,
					Height:   250,
					ImageURL: "http://localhost/media/other.jpg",
					Mime:     "image/jpeg",
				},
			},
		},
	})

	w, h := int64(300), int64(250)
	req := &openrtb2.BidRequest{
		ID:     "req-display-1",
		Imp:    []openrtb2.Imp{{ID: "1", BidFloor: 0.4, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
		Site:   &openrtb2.Site{ID: "s1", Domain: "pub.example", Cat: []string{"IAB24"}},
		Device: &openrtb2.Device{IP: "203.0.113.1", DeviceType: adcom1.DevicePC, Geo: &openrtb2.Geo{Country: "US"}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-live","name":"Live"}`)},
	}

	// 1. Горячий путь БЕЗ трассировки
	resp, err := Run(context.Background(), auctionID, req)
	if err != nil {
		t.Fatalf("hot path error: %v", err)
	}
	if resp == nil || len(resp.SeatBid) != 1 || len(resp.SeatBid[0].Bid) != 1 {
		t.Fatalf("expected 1 bid, got %#v", resp)
	}
	b := resp.SeatBid[0].Bid[0]
	if b.CID != camp1ID.String() || b.CrID != cr1ID.String() || b.MType != openrtb2.MarkupBanner {
		t.Fatalf("unexpected bid: %#v", b)
	}
	if !strings.Contains(b.AdM, "http://localhost/media/banner.jpg") {
		t.Fatalf("unexpected adm: %s", b.AdM)
	}
	if b.Price != 1.5 {
		t.Fatalf("expected winner CPM 1.5 as price, got %v", b.Price)
	}

	// 2. Путь с трассировкой для camp1 (совпадает!)
	tr1 := trace.New(10, camp1ID)
	resp2, err := Run(trace.With(context.Background(), tr1), auctionID, req)
	if err != nil || resp2 == nil {
		t.Fatalf("traced match failed: resp=%v err=%v", resp2, err)
	}
	if !tr1.TargetPassed || tr1.WinnerCampaignID == nil || *tr1.WinnerCampaignID != camp1ID {
		t.Fatalf("expected camp1 to win in trace, got %#v", tr1)
	}
	foundTargetStep := false
	for _, s := range tr1.Steps {
		if s.Code == "filter_targets" {
			foundTargetStep = true
			if s.BeforeCount != 2 || s.AfterCount != 1 || s.DroppedCount != 1 || s.TargetDropped {
				t.Fatalf("unexpected filter_targets trace step: %#v", s)
			}
			if len(s.Dropped) != 1 || s.Dropped[0].BitID != 20 || !strings.Contains(s.Dropped[0].Reason, "Тип устройства") {
				t.Fatalf("expected camp2 drop on filter_targets, got %#v", s.Dropped)
			}
		}
	}
	if !foundTargetStep {
		t.Fatalf("missing filter_targets step in trace: %#v", tr1.Steps)
	}

	// 3. Путь с трассировкой для camp2 (отсев по таргету device_type!)
	tr2 := trace.New(20, camp2ID)
	_, err = Run(trace.With(context.Background(), tr2), auctionID, req)
	if err != nil {
		t.Fatalf("traced drop error: %v", err)
	}
	droppedWithReason := false
	for _, s := range tr2.Steps {
		if s.Code == "filter_targets" && s.TargetDropped && strings.Contains(s.Reason, "Тип устройства") {
			droppedWithReason = true
		}
	}
	if !droppedWithReason {
		t.Fatalf("expected camp2 to drop on filter_targets with device_type reason, got %#v", tr2.Steps)
	}

	// 4. Путь с трассировкой для camp1 с неверным размером баннера — отсев на filter_creatives с причиной размера!
	bw, bh := int64(728), int64(90)
	reqWrongSize := *req
	reqWrongSize.Imp = []openrtb2.Imp{{ID: "1", BidFloor: 0.4, Banner: &openrtb2.Banner{W: &bw, H: &bh}}}
	tr3 := trace.New(10, camp1ID)
	resp3, err := Run(trace.With(context.Background(), tr3), auctionID, &reqWrongSize)
	if err != nil || resp3 != nil {
		t.Fatalf("expected no bid for wrong size, got resp=%v err=%v", resp3, err)
	}
	sizeDropped := false
	for _, s := range tr3.Steps {
		if s.Code == "filter_creatives" && s.TargetDropped && strings.Contains(s.Reason, "300x250") && strings.Contains(s.Reason, "728x90") {
			sizeDropped = true
		}
	}
	if !sizeDropped {
		t.Fatalf("expected filter_creatives drop reason with sizes, got %#v", tr3.Steps)
	}
}

func TestVideoNativeURLFullPipelines(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	srcID := uuid.New()
	source.Remember(domain.Source{ID: srcID, SourceID: "src-all", Name: "All", Status: domain.StatusActive})

	now := time.Now().Unix()

	// Video
	vidAuc := uuid.New()
	vidCamp := uuid.New()
	vidCr := uuid.New()
	putAuction(domain.Auction{ID: vidAuc, Format: domain.FormatVideo, Status: domain.StatusActive, Floor: 1.2, Payment: domain.PaymentPerShow, CampaignBits: []uint32{31}})

	// Native
	natAuc := uuid.New()
	natCamp := uuid.New()
	natCr := uuid.New()
	putAuction(domain.Auction{ID: natAuc, Format: domain.FormatNative, Status: domain.StatusActive, Floor: 0.8, Payment: domain.PaymentPerClick, CampaignBits: []uint32{32}})

	// URL
	urlAuc := uuid.New()
	urlCamp := uuid.New()
	urlCr := uuid.New()
	putAuction(domain.Auction{ID: urlAuc, Format: domain.FormatURL, Status: domain.StatusActive, Floor: 0.3, Payment: domain.PaymentPerShow, CampaignBits: []uint32{33}})

	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init(
		[]domain.CampaignBit{
			{BitID: 31, Format: "video"},
			{BitID: 32, Format: "native"},
			{BitID: 33, Format: "url"},
		},
		[]domain.CampaignTarget{
			{BitID: 32, Dimension: "context", TargetFlag: 1, IsExclude: false},
			{BitID: 32, Dimension: "plcmttype", TargetFlag: 1, IsExclude: false},
		},
	)
	filter.SetCampaignTargetFilter(tf)

	campaignstore.Replace(map[uint32]domain.Campaign{
		31: {
			BitID: 31, ID: vidCamp, OwnerID: uuid.New(), Format: domain.FormatVideo, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 2,

			Video: []domain.VideoCreative{{
				Creative:    domain.Creative{ID: vidCr, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://vid.example"},
				VastURL:     "http://localhost/media/clip.mp4",
				Mimes:       []string{"video/mp4"},
				Duration:    15,
				Width:       1280,
				Height:      720,
				SkipAfter:   5,
				Placement:   1,
				Linearity:   1,
				StartDelay:  0,
				RedirectURL: "https://vid.example/click",
			}},
		},
		32: {
			BitID: 32, ID: natCamp, OwnerID: uuid.New(), Format: domain.FormatNative, Status: domain.StatusActive, Payment: domain.PaymentPerClick, CPM: 1,

			Native: []domain.NativeCreative{{
				Creative: domain.Creative{ID: natCr, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://nat.example"},
				Version:  "1.2",
				LinkURL:  "https://nat.example/offer",
				Assets: []domain.NativeAsset{
					{Code: 1, Kind: domain.NativeTitle, Required: true, Text: "Hello Native"},
					{Code: 3, Kind: domain.NativeImage, Required: true, ImageURL: "http://localhost/media/nat.jpg", Width: 600, Height: 314},
				},
			}},
		},
		33: {
			BitID: 33, ID: urlCamp, OwnerID: uuid.New(), Format: domain.FormatURL, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 0.5,
			URL: []domain.URLCreative{{
				Creative:    domain.Creative{ID: urlCr, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://pop.example"},
				RedirectURL: "https://pop.example/go",
				Tab:         domain.TabRedirect302,
			}},
		},
	})

	// Тест Video
	skip := int8(1)
	sd := adcom1.StartDelay(0)
	vResp, err := Run(context.Background(), vidAuc, withSite(&openrtb2.BidRequest{
		ID:     "v1",
		Imp:    []openrtb2.Imp{{ID: "1", Video: &openrtb2.Video{MIMEs: []string{"video/mp4"}, MinDuration: 5, MaxDuration: 30, Placement: 1, Linearity: 1, StartDelay: &sd, Skip: &skip}}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-all"}`)},
	}))
	if err != nil || vResp == nil || !strings.Contains(vResp.SeatBid[0].Bid[0].AdM, "<VAST") || !strings.Contains(vResp.SeatBid[0].Bid[0].AdM, "clip.mp4") {
		t.Fatalf("unexpected video bid response: resp=%#v err=%v", vResp, err)
	}

	// Тест Native
	nResp, err := Run(context.Background(), natAuc, withSite(&openrtb2.BidRequest{
		ID: "n1",
		Imp: []openrtb2.Imp{{ID: "1", Native: &openrtb2.Native{
			Ver:     "1.2",
			Request: `{"native":{"ver":"1.2","context":1,"plcmttype":1,"assets":[{"id":1,"required":1,"title":{"len":80}},{"id":2,"required":1,"img":{"type":3,"w":600,"h":314}}]}}`,
		}}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-all"}`)},
	}))
	if err != nil || nResp == nil || !strings.Contains(nResp.SeatBid[0].Bid[0].AdM, "Hello Native") {
		t.Fatalf("unexpected native bid response: resp=%#v err=%v", nResp, err)
	}

	// Тест URL (Pops)
	uResp, err := Run(context.Background(), urlAuc, withSite(&openrtb2.BidRequest{
		ID:     "u1",
		Imp:    []openrtb2.Imp{{ID: "1"}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-all"}`)},
	}))
	if err != nil || uResp == nil || uResp.SeatBid[0].Bid[0].AdM != "https://pop.example/go" {
		t.Fatalf("unexpected url bid response: resp=%#v err=%v", uResp, err)
	}
}

func TestCPMHighestWinsFixedPriceAndFloorDrop(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	lowID, highID := uuid.New(), uuid.New()
	lowCr, highCr := uuid.New(), uuid.New()
	openID, fixedID := uuid.New(), uuid.New()
	now := time.Now().Unix()

	creative := func(id uuid.UUID) []domain.DisplayCreative {
		return []domain.DisplayCreative{{
			Creative: domain.Creative{ID: id, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://cpm.example"},
			Width:    300,
			Height:   250,
			ImageURL: "http://localhost/media/cpm.jpg",
			Mime:     "image/jpeg",
		}}
	}

	putAuction(domain.Auction{
		ID: openID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 0.5, Payment: domain.PaymentPerShow, CampaignBits: []uint32{41, 42},
	})
	putAuction(domain.Auction{
		ID: fixedID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 0.5, FixedPrice: true, Payment: domain.PaymentPerShow, CampaignBits: []uint32{41, 42},
	})

	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 41, Format: "display"}, {BitID: 42, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)

	campaignstore.Replace(map[uint32]domain.Campaign{
		41: {BitID: 41, ID: lowID, OwnerID: uuid.New(), Title: "Low", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 0.1, Display: creative(lowCr)},
		42: {BitID: 42, ID: highID, OwnerID: uuid.New(), Title: "High", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 2.4, Display: creative(highCr)},
	})

	w, h := int64(300), int64(250)
	req := withSite(&openrtb2.BidRequest{
		ID:  "cpm-1",
		Imp: []openrtb2.Imp{{ID: "1", BidFloor: 0.4, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	})

	resp, err := Run(context.Background(), openID, req)
	if err != nil || resp == nil {
		t.Fatalf("open auction: resp=%v err=%v", resp, err)
	}
	b := resp.SeatBid[0].Bid[0]
	if b.CID != highID.String() || b.Price != 2.4 {
		t.Fatalf("expected high CPM winner at 2.4, got cid=%s price=%v", b.CID, b.Price)
	}

	fixed, err := Run(context.Background(), fixedID, req)
	if err != nil || fixed == nil {
		t.Fatalf("fixed auction: resp=%v err=%v", fixed, err)
	}
	fb := fixed.SeatBid[0].Bid[0]
	if fb.CID != highID.String() || fb.Price != 0.5 {
		t.Fatalf("expected fixed price 0.5, got cid=%s price=%v", fb.CID, fb.Price)
	}

	tr := trace.New(41, lowID)
	_, err = Run(trace.With(context.Background(), tr), openID, req)
	if err != nil {
		t.Fatalf("trace: %v", err)
	}
	droppedFloor := false
	for _, s := range tr.Steps {
		if s.Code != "filter_cpm" {
			continue
		}
		for _, d := range s.Dropped {
			if d.BitID == 41 && strings.Contains(d.Reason, "ниже минимальной ставки") {
				droppedFloor = true
			}
		}
	}
	if !droppedFloor {
		t.Fatalf("expected low CPM drop on filter_cpm, got %#v", tr.Steps)
	}
}

func TestDrawChancesFollowCPM(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	lowID, highID := uuid.New(), uuid.New()
	lowCr, highCr := uuid.New(), uuid.New()
	auctionID := uuid.New()
	now := time.Now().Unix()
	creative := func(id uuid.UUID) []domain.DisplayCreative {
		return []domain.DisplayCreative{{
			Creative: domain.Creative{ID: id, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://cpm.example"},
			Width:    300,
			Height:   250,
			ImageURL: "http://localhost/media/cpm.jpg",
			Mime:     "image/jpeg",
		}}
	}

	putAuction(domain.Auction{
		ID: auctionID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 0.5, Payment: domain.PaymentPerShow, CampaignBits: []uint32{51, 52},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 51, Format: "display"}, {BitID: 52, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		51: {BitID: 51, ID: lowID, OwnerID: uuid.New(), Title: "Low", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 1, Display: creative(lowCr)},
		52: {BitID: 52, ID: highID, OwnerID: uuid.New(), Title: "High", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 3, Display: creative(highCr)},
	})

	w, h := int64(300), int64(250)
	tr := trace.New(0, uuid.Nil)
	resp, err := Run(trace.With(context.Background(), tr), auctionID, withSite(&openrtb2.BidRequest{
		ID:  "draw-1",
		Imp: []openrtb2.Imp{{ID: "1", BidFloor: 0.4, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	}))
	if err != nil || resp == nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	if len(tr.Chances) != 2 {
		t.Fatalf("chances %#v", tr.Chances)
	}
	byID := map[uuid.UUID]float64{}
	for _, item := range tr.Chances {
		byID[item.CampaignID] = item.Chance
	}
	if byID[lowID] != 0.25 || byID[highID] != 0.75 {
		t.Fatalf("expected 25/75, got %#v", byID)
	}
	var drawChances []trace.Chance
	for _, s := range tr.Steps {
		if s.Code == "draw" {
			drawChances = s.Chances
		}
	}
	if len(drawChances) != 2 {
		t.Fatalf("draw step chances %#v", drawChances)
	}
	cid := resp.SeatBid[0].Bid[0].CID
	if cid != lowID.String() && cid != highID.String() {
		t.Fatalf("winner %s", cid)
	}
}

func TestFixedPriceEqualChances(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	lowID, midID, highID := uuid.New(), uuid.New(), uuid.New()
	lowCr, midCr, highCr := uuid.New(), uuid.New(), uuid.New()
	auctionID := uuid.New()
	now := time.Now().Unix()
	creative := func(id uuid.UUID) []domain.DisplayCreative {
		return []domain.DisplayCreative{{
			Creative: domain.Creative{ID: id, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://fixed.example"},
			Width:    300,
			Height:   250,
			ImageURL: "http://localhost/media/fixed.jpg",
			Mime:     "image/jpeg",
		}}
	}

	putAuction(domain.Auction{
		ID: auctionID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 10, FixedPrice: true, Payment: domain.PaymentPerShow, CampaignBits: []uint32{61, 62, 63},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{
		{BitID: 61, Format: "display"},
		{BitID: 62, Format: "display"},
		{BitID: 63, Format: "display"},
	}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		61: {BitID: 61, ID: lowID, OwnerID: uuid.New(), Title: "Below", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 8, Display: creative(lowCr)},
		62: {BitID: 62, ID: midID, OwnerID: uuid.New(), Title: "Mid", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 12, Display: creative(midCr)},
		63: {BitID: 63, ID: highID, OwnerID: uuid.New(), Title: "High", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 14, Display: creative(highCr)},
	})

	w, h := int64(300), int64(250)
	tr := trace.New(61, lowID)
	resp, err := Run(trace.With(context.Background(), tr), auctionID, withSite(&openrtb2.BidRequest{
		ID:  "fixed-equal",
		Imp: []openrtb2.Imp{{ID: "1", BidFloor: 10, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	}))
	if err != nil || resp == nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	b := resp.SeatBid[0].Bid[0]
	if b.Price != 10 {
		t.Fatalf("price %v", b.Price)
	}
	if b.CID != midID.String() && b.CID != highID.String() {
		t.Fatalf("winner %s", b.CID)
	}
	if len(tr.Chances) != 2 {
		t.Fatalf("chances %#v", tr.Chances)
	}
	byID := map[uuid.UUID]float64{}
	for _, item := range tr.Chances {
		byID[item.CampaignID] = item.Chance
	}
	if byID[midID] != 0.5 || byID[highID] != 0.5 {
		t.Fatalf("expected 50/50, got %#v", byID)
	}
	droppedFloor := false
	drawTitle := ""
	for _, s := range tr.Steps {
		if s.Code == "filter_cpm" {
			for _, d := range s.Dropped {
				if d.BitID == 61 && strings.Contains(d.Reason, "ниже минимальной ставки") {
					droppedFloor = true
				}
			}
		}
		if s.Code == "draw" {
			drawTitle = s.Title
		}
	}
	if !droppedFloor {
		t.Fatalf("expected CPM 8 drop, got %#v", tr.Steps)
	}
	if drawTitle != "Выпадение кампании" {
		t.Fatalf("draw title %q", drawTitle)
	}
}

func TestFixedPriceRequestFloorNoBid(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)

	highID := uuid.New()
	highCr := uuid.New()
	auctionID := uuid.New()
	now := time.Now().Unix()

	putAuction(domain.Auction{
		ID: auctionID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 10, FixedPrice: true, Payment: domain.PaymentPerShow, CampaignBits: []uint32{71},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 71, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		71: {
			BitID: 71, ID: highID, OwnerID: uuid.New(), Title: "High", Format: domain.FormatDisplay,
			Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 20,
			Display: []domain.DisplayCreative{{
				Creative: domain.Creative{ID: highCr, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://fixed.example"},
				Width:    300,
				Height:   250,
				ImageURL: "http://localhost/media/fixed.jpg",
				Mime:     "image/jpeg",
			}},
		},
	})

	w, h := int64(300), int64(250)
	tr := trace.New(71, highID)
	resp, err := Run(trace.With(context.Background(), tr), auctionID, withSite(&openrtb2.BidRequest{
		ID:  "fixed-above",
		Imp: []openrtb2.Imp{{ID: "1", BidFloor: 15, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	}))
	if err != nil || resp != nil {
		t.Fatalf("expected no bid, resp=%v err=%v", resp, err)
	}
	var reason string
	for _, s := range tr.Steps {
		if s.Code == "filter_cpm" {
			reason = s.Reason
		}
	}
	if !strings.Contains(reason, "выше фиксированной цены") {
		t.Fatalf("reason %q steps %#v", reason, tr.Steps)
	}
}
