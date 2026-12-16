package stat

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/pipeline/dicts"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// OnBid кладёт снимок живой ставки и шлёт локальный bid. Тест аукциона — нет.
func OnBid(ctx context.Context, auction domain.Auction, req *openrtb2.BidRequest, resp *openrtb2.BidResponse) {
	if trace.From(ctx) != nil {
		return
	}
	rt := Current()
	if rt == nil || rt.Look == nil || rt.Look.Local == nil || req == nil || resp == nil {
		return
	}
	if len(resp.SeatBid) == 0 || len(resp.SeatBid[0].Bid) == 0 {
		return
	}
	bid := resp.SeatBid[0].Bid[0]
	if bid.ID == "" {
		return
	}
	snap := snapshotOf(ctx, rt, auction, req, bid)
	rt.Look.Local.Put(snap)
	Emit(KindBid, snap.BidID)
}

func snapshotOf(ctx context.Context, rt *Runtime, auction domain.Auction, req *openrtb2.BidRequest, bid openrtb2.Bid) BidDto {
	facts, _ := dicts.Facts(ctx)
	campID, _ := uuid.Parse(bid.CID)
	crID, _ := uuid.Parse(bid.CrID)
	payment := auction.Payment
	spend := budget.Micros(bid.Price)
	if camp, ok := campaignstore.ByID(campID); ok {
		if camp.Payment != 0 {
			payment = camp.Payment
		}
	}
	userID := ""
	if req != nil && req.User != nil {
		userID = req.User.ID
	}
	var sourceID uuid.UUID
	if ext := bidrequest.SourceOf(req); ext.ID != "" {
		if src, ok := infracache.PeekSource(ext.ID); ok {
			sourceID = src.ID
		}
	}
	day := time.Now().UTC().Truncate(24 * time.Hour)
	if rt != nil {
		day = rt.Day(time.Now())
	}
	reqID := ""
	if req != nil {
		reqID = req.ID
	}
	advertise := ""
	if b := budget.Current(); b != nil {
		advertise = b.Advertise()
	}
	return BidDto{
		BidID:           bid.ID,
		RequestID:       reqID,
		ImpID:           bid.ImpID,
		UserID:          userID,
		CampaignID:      campID,
		CreativeID:      crID,
		AuctionID:       auction.ID,
		SourceID:        sourceID,
		SiteID:          bidrequest.TrafficOf(req).SiteID,
		CountryID:       facts.Country,
		OSID:            facts.OS,
		DeviceModelID:   facts.DeviceModel,
		DeviceLangID:    facts.DeviceLang,
		ISPID:           facts.ISP,
		CarrierID:       facts.Carrier,
		ClientID:        facts.Client,
		ClientVersionID: facts.ClientVersion,
		DeviceType:      u8(facts.DeviceType),
		IPv6:            facts.IsIPv6,
		Mobile:          facts.IsMobileNetwork,
		Format:          FormatOf(facts.IsInApp),
		AuctionFormat:   auction.Format,
		Payment:         payment,
		SpendMicros:     spend,
		Day:             day,
		EventAt:         time.Now().UTC(),
		Advertise:       advertise,
		Landing:         landingOf(crID, req, bid.Price, payment),
	}
}

// landingOf запоминает раскрытую посадку, только если в шаблоне есть макрос.
func landingOf(creativeID uuid.UUID, req *openrtb2.BidRequest, price float64, pay domain.Payment) string {
	tpl, ok := campaignstore.TargetURL(creativeID)
	if !ok || !bid.Has(tpl) {
		return ""
	}
	return bid.Expand(tpl, req, price, pay)
}

func u8(v uint64) uint8 {
	if v > 255 {
		return 255
	}
	return uint8(v)
}

// Notice шлёт событие после nurl/show/click. Снимок ищет обработчик Fanout.
func Notice(kind Kind, key budget.Key) {
	if !key.Ok() {
		return
	}
	switch kind {
	case KindNurl, KindShow, KindClick:
		Emit(kind, key.ID)
	}
}
