package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"ad-network/demand/internal/app/cluster"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

var walletLoss = func(id string) {}
var walletWin = func(id string) {}
var walletShow = func(id string, user, campaign uuid.UUID, payment domain.Payment, micros int64) {}
var walletClick = func(id string, user, campaign uuid.UUID, payment domain.Payment, micros int64) {}

// UseWallet подключает журнал кошелька. Формулы баланса остаются в модуле.
func UseWallet(loss, win func(id string), show, click func(id string, user, campaign uuid.UUID, payment domain.Payment, micros int64)) {
	if loss != nil {
		walletLoss = loss
	}
	if win != nil {
		walletWin = win
	}
	if show != nil {
		walletShow = show
	}
	if click != nil {
		walletClick = click
	}
}

var hopTimeout = 2 * time.Second

// runAfter уносит работу с владельцем с ответа клиенту. Тесты вызывают сразу.
var runAfter = func(fn func()) { go fn() }

var peerList = cluster.PeerURLs

var callPeer = defaultCallPeer

func defaultCallPeer(raw string) (stat.BidDto, int) {
	ctx, cancel := context.WithTimeout(context.Background(), hopTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return stat.BidDto{}, 0
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return stat.BidDto{}, 0
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return stat.BidDto{}, resp.StatusCode
	}
	var dto stat.BidDto
	if err := json.NewDecoder(resp.Body).Decode(&dto); err != nil {
		return stat.BidDto{}, resp.StatusCode
	}
	return dto, http.StatusOK
}

func flush(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func bidID(r *http.Request) string {
	return r.URL.Query().Get("id")
}

func localStore() stat.Store {
	rt := stat.Current()
	if rt == nil || rt.Look == nil {
		return nil
	}
	return rt.Look.Local
}

func localDTO(id string) (stat.BidDto, bool) {
	s := localStore()
	if s == nil {
		return stat.BidDto{}, false
	}
	return s.Get(id)
}

func putDTO(dto stat.BidDto) {
	s := localStore()
	if s == nil || dto.BidID == "" {
		return
	}
	s.Put(dto)
}

func dropDTO(id string) {
	s := localStore()
	if s == nil {
		return
	}
	s.Drop(id)
}

func isOwner(dto stat.BidDto) bool {
	b := budget.Current()
	if b == nil {
		return false
	}
	return b.Mine(dto.Advertise)
}

func selfAdvertise() string {
	if b := budget.Current(); b != nil {
		return b.Advertise()
	}
	return ""
}

func internalURL(advertise, kind, id string) string {
	return strings.TrimRight(advertise, "/") + "/internal/bid/" + kind + "?id=" + url.QueryEscape(id)
}

func deliver(kind, id string) (stat.BidDto, bool) {
	if id == "" {
		return stat.BidDto{}, false
	}
	dto, ok := localDTO(id)
	if ok && isOwner(dto) {
		applyLocal(kind, id, dto)
		return dto, true
	}
	if ok && dto.Advertise != "" {
		got, code := callPeer(internalURL(dto.Advertise, kind, id))
		if code == http.StatusOK {
			if got.BidID == "" {
				got = dto
			}
			putDTO(got)
			return got, true
		}
		dropDTO(id)
	}
	self := selfAdvertise()
	for _, addr := range peerList() {
		addr = strings.TrimRight(addr, "/")
		if addr == "" || addr == self {
			continue
		}
		got, code := callPeer(internalURL(addr, kind, id))
		if code == http.StatusOK {
			putDTO(got)
			return got, true
		}
	}
	return stat.BidDto{}, false
}

func applyLocal(kind, id string, dto stat.BidDto) {
	b := budget.Current()
	key := budget.Key{ID: id}
	if b == nil || !key.Ok() {
		return
	}
	switch kind {
	case "win":
		b.ExtendWin(key)
		stat.Notice(stat.KindNurl, key)
		walletWin(id)
	case "loss":
		b.Release(key)
		walletLoss(id)
	case "show":
		b.CommitShow(key)
		stat.Notice(stat.KindShow, key)
		walletShow(id, ownerOf(dto), dto.CampaignID, dto.Payment, dto.SpendMicros)
	case "click":
		b.CommitClick(key)
		stat.Notice(stat.KindClick, key)
		walletClick(id, ownerOf(dto), dto.CampaignID, dto.Payment, dto.SpendMicros)
	case "direct":
		pay := dto.Payment
		if p := b.OpenHold(key).Payment; p != 0 {
			pay = p
		}
		if pay == domain.PaymentPerShow {
			b.CommitShow(key)
			stat.Notice(stat.KindShow, key)
			walletShow(id, ownerOf(dto), dto.CampaignID, pay, dto.SpendMicros)
			return
		}
		b.CommitClick(key)
		stat.Notice(stat.KindClick, key)
		walletClick(id, ownerOf(dto), dto.CampaignID, pay, dto.SpendMicros)
	}
}

func ownerOf(dto stat.BidDto) uuid.UUID {
	if c, ok := campaignstore.ByID(dto.CampaignID); ok {
		return c.OwnerID
	}
	return uuid.Nil
}

func writeInternal(w http.ResponseWriter, r *http.Request, kind string) {
	id := bidID(r)
	dto, ok := localDTO(id)
	if !ok || !isOwner(dto) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	applyLocal(kind, id, dto)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(dto)
}

func landingOfDTO(dto stat.BidDto) (string, bool) {
	if dto.Landing != "" {
		return dto.Landing, true
	}
	if dto.CreativeID == uuid.Nil {
		return "", false
	}
	dest, ok := campaignstore.TargetURL(dto.CreativeID)
	return dest, ok
}

// InternalBidWin закрывает win у владельца. Чужой advertise — 204.
func InternalBidWin(w http.ResponseWriter, r *http.Request) {
	writeInternal(w, r, "win")
}

func InternalBidLoss(w http.ResponseWriter, r *http.Request) {
	writeInternal(w, r, "loss")
}

func InternalBidShow(w http.ResponseWriter, r *http.Request) {
	writeInternal(w, r, "show")
}

func InternalBidClick(w http.ResponseWriter, r *http.Request) {
	writeInternal(w, r, "click")
}

func InternalBidDirect(w http.ResponseWriter, r *http.Request) {
	writeInternal(w, r, "direct")
}

// BidWin отвечает 200 и удлиняет удержание у владельца.
func BidWin(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	flush(w)
	id := bidID(r)
	runAfter(func() { deliver("win", id) })
}

// BidLoss отвечает 200 и возвращает открытый остаток у владельца.
func BidLoss(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	flush(w)
	id := bidID(r)
	runAfter(func() { deliver("loss", id) })
}

// BidShow отвечает 204 и списывает показ у владельца.
func BidShow(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
	flush(w)
	id := bidID(r)
	runAfter(func() { deliver("show", id) })
}

// BidTrackClick отвечает 204 и коммитит клик после ответа. Редиректа нет.
func BidTrackClick(w http.ResponseWriter, r *http.Request) {
	id := bidID(r)
	w.WriteHeader(http.StatusNoContent)
	flush(w)
	runAfter(func() { deliver("click", id) })
}

// BidClick сразу отдаёт 302 на target_url креатива. URL из запроса не берём.
func BidClick(w http.ResponseWriter, r *http.Request) {
	id := bidID(r)
	dto, ok := deliver("click", id)
	if dest, land := landingOfDTO(dto); ok && land {
		http.Redirect(w, r, dest, http.StatusFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// BidDirect сразу 302 на посадку и коммитит показ или клик по модели оплаты.
func BidDirect(w http.ResponseWriter, r *http.Request) {
	id := bidID(r)
	dto, ok := deliver("direct", id)
	if dest, land := landingOfDTO(dto); ok && land {
		http.Redirect(w, r, dest, http.StatusFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
