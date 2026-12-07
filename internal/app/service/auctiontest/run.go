package auctiontest

import (
	"context"
	"time"

	"ad-network/demand/internal/app/service/auction"
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/load"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// releaseReserve снимает резерв кошелька после теста. Журнал тест не пишет.
var releaseReserve = func(id string) {}

// fundPurse забирает порцию на цену ставки до прогона. На боевом bid path пусто.
var fundPurse = func(context.Context, uuid.UUID, int64) error { return nil }

// UseWallet подключает снятие резерва. Пока кошелёк не подставлен, вызов пустой.
func UseWallet(release func(id string)) {
	if release != nil {
		releaseReserve = release
	}
}

// UseFund подключает добор порции перед тестом аукциона.
func UseFund(fund func(context.Context, uuid.UUID, int64) error) {
	if fund != nil {
		fundPurse = fund
	}
}

func releaseFinance(resp *openrtb2.BidResponse) {
	if resp == nil {
		return
	}
	for i := range resp.SeatBid {
		for j := range resp.SeatBid[i].Bid {
			if resp.SeatBid[i].Bid[j].ID != "" {
				releaseReserve(resp.SeatBid[i].Bid[j].ID)
			}
		}
	}
}

// primePurses добирает порцию на цену ставки до прогона теста.
// Боевой bid path сюда не заходит: там порцию забирает фоновый тик.
func primePurses(ctx context.Context, auctionID uuid.UUID, req *openrtb2.BidRequest) {
	auc, err := cache.Auction(auctionID, func() (domain.Auction, error) {
		return load.Auction(ctx, auctionID)
	})
	if err != nil {
		return
	}
	need := map[uuid.UUID]int64{}
	for _, bit := range auc.CampaignBits {
		camp, ok := campaignstore.Get(bit)
		if !ok || camp.OwnerID == uuid.Nil {
			continue
		}
		stamped := bid.StampRequestPrice(nil, auc, camp, req)
		price := bid.BidPriceOf(auc, stamped.CPM)
		if price <= 0 {
			price = stamped.CPM
		}
		micros := budget.Micros(price)
		if micros > need[camp.OwnerID] {
			need[camp.OwnerID] = micros
		}
	}
	for user, micros := range need {
		_ = fundPurse(ctx, user, micros)
	}
}

// Run собирает внутренний BidRequest и вызывает auction.Run с read-only трассировкой нескольких кампаний.
// Заполненный params.BidRequest идёт как тело запроса, поля Params в него не подмешиваются.
func Run(ctx context.Context, auctionID uuid.UUID, params Params) (Result, error) {
	var built builtRequest
	var err error
	if hasBidRequest(params.BidRequest) {
		built, err = RequestFromBody(ctx, auctionID, params.BidRequest)
	} else {
		built, err = BuildRequest(ctx, auctionID, params)
	}
	if err != nil {
		return Result{}, err
	}
	applyPublicSecure(&built.Request)
	primePurses(ctx, auctionID, &built.Request)

	collector := trace.New(0, uuid.Nil)
	start := time.Now()
	resp, err := auction.Run(trace.With(ctx, collector), auctionID, &built.Request)
	releaseFinance(resp)
	elapsed := float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		return Result{}, err
	}

	out := Result{
		Auction:          built.Auction,
		AppliedParams:    orEmpty(built.Params),
		PassedCampaigns:  orEmpty(collector.Passed),
		Chances:          orEmpty(collector.Chances),
		DroppedCampaigns: orEmpty(collector.Dropped),
		Steps:            orEmpty(collector.Steps),
		DurationMs:       elapsed,
		BidRequest:       built.Request,
	}

	if resp != nil && collector.WinnerCampaignID != nil {
		stripBilling(resp)
		out.Winner = winnerOf(*collector.WinnerCampaignID, collector.WinnerCreativeID, collector.Passed, resp)
	}
	out.Budgets = collectBudgets(ctx, collector, out.Winner)

	return out, nil
}

func collectBudgets(ctx context.Context, tr *trace.Collector, winner *Winner) []budget.Snapshot {
	seen := map[uuid.UUID]struct{}{}
	out := []budget.Snapshot{}
	add := func(id uuid.UUID, title string) {
		if id == uuid.Nil {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		c, ok := campaignstore.ByID(id)
		if !ok {
			c.ID = id
			c.Title = title
		}
		s := budget.View(ctx, c)
		if s.Title == "" {
			s.Title = title
		}
		if len(s.Counters) == 0 {
			return
		}
		out = append(out, s)
	}
	if winner != nil {
		add(winner.ID, winner.Title)
	}
	for _, item := range tr.Passed {
		add(item.CampaignID, item.Title)
	}
	for _, item := range tr.Dropped {
		add(item.CampaignID, item.Title)
	}
	return out
}

// applyPublicSecure ставит imp.secure по схеме budget.public, если в запросе его нет.
// Иначе ссылки теста становятся https на хост, который слушает http, и креатив не открывается.
func applyPublicSecure(req *openrtb2.BidRequest) {
	if req == nil || len(req.Imp) == 0 || req.Imp[0].Secure != nil {
		return
	}
	req.Imp[0].Secure = budget.SecureFlag()
}

func stripBilling(resp *openrtb2.BidResponse) {
	if resp == nil {
		return
	}
	for i := range resp.SeatBid {
		for j := range resp.SeatBid[i].Bid {
			resp.SeatBid[i].Bid[j].NURL = ""
			resp.SeatBid[i].Bid[j].LURL = ""
			resp.SeatBid[i].Bid[j].BURL = ""
		}
	}
}

func winnerOf(campaignID uuid.UUID, creativeID *uuid.UUID, passed []trace.CampaignRef, resp *openrtb2.BidResponse) *Winner {
	w := &Winner{ID: campaignID, BidResponse: resp}
	if creativeID != nil {
		w.CreativeID = *creativeID
	}
	for _, item := range passed {
		if item.CampaignID == campaignID {
			w.Title = item.Title
			w.CPM = item.CPM
			w.BidCPM = item.BidCPM
			break
		}
	}
	if resp != nil && len(resp.SeatBid) > 0 && len(resp.SeatBid[0].Bid) > 0 {
		w.Price = resp.SeatBid[0].Bid[0].Price
	}
	return w
}

func orEmpty[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
