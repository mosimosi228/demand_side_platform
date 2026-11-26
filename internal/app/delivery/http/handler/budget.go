package handler

import (
	"context"
	"io"
	"net/http"
	"time"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

// hop ходит владельцу после ответа клиенту. Тесты подменяют.
var hop = hopOwner

var hopTimeout = 2 * time.Second

// runAfter уносит работу с владельцем с ответа клиенту. Тесты вызывают сразу.
var runAfter = func(fn func()) { go fn() }

func hopOwner(raw string) {
	ctx, cancel := context.WithTimeout(context.Background(), hopTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

func noticeKey(r *http.Request) budget.Key {
	return budget.Key{ID: r.URL.Query().Get("id")}
}

func noticeStat(r *http.Request, kind stat.Kind) {
	if r.URL.Query().Get("hop") == "1" {
		return
	}
	stat.Notice(kind, noticeKey(r))
}

func flush(w http.ResponseWriter) {
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// dispatch отвечает клиенту уже выше. Здесь либо свой Book, либо один hop владельцу.
func dispatch(r *http.Request, local func(*budget.Book, budget.Key)) {
	q := r.URL.Query()
	key := budget.Key{ID: q.Get("id")}
	s := q.Get("s")
	hopv := q.Get("hop")
	path := r.URL.Path
	raw := r.URL.RawQuery
	runAfter(func() {
		b := budget.Current()
		if b == nil || !key.Ok() {
			return
		}
		if b.Mine(s) {
			local(b, key)
			return
		}
		if hopv == "1" {
			return
		}
		dest, ok := budget.ForwardURL(s, path, raw)
		if !ok {
			return
		}
		hop(dest)
	})
}

func redirectLanding(w http.ResponseWriter, r *http.Request) {
	cr, err := uuid.Parse(r.URL.Query().Get("cr"))
	if dest, ok := campaignstore.TargetURL(cr); err == nil && ok {
		http.Redirect(w, r, dest, http.StatusFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func paymentOf(r *http.Request, b *budget.Book, key budget.Key) domain.Payment {
	if b != nil {
		if p := b.OpenHold(key).Payment; p != 0 {
			return p
		}
	}
	cr, err := uuid.Parse(r.URL.Query().Get("cr"))
	if err != nil {
		return 0
	}
	return campaignstore.PaymentOf(cr)
}

func commitByPayment(b *budget.Book, key budget.Key, pay domain.Payment) {
	if pay == domain.PaymentPerShow {
		b.CommitShow(key)
		return
	}
	b.CommitClick(key)
}

// BudgetWin отвечает 200 и удлиняет удержание у владельца.
func BudgetWin(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	flush(w)
	dispatch(r, func(b *budget.Book, key budget.Key) { b.ExtendWin(key) })
	noticeStat(r, stat.KindNurl)
}

// BudgetLoss отвечает 200 и возвращает открытый остаток у владельца.
func BudgetLoss(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	flush(w)
	dispatch(r, func(b *budget.Book, key budget.Key) { b.Release(key) })
}

// BudgetShow отвечает 204 и списывает показ у владельца.
func BudgetShow(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
	flush(w)
	dispatch(r, func(b *budget.Book, key budget.Key) { b.CommitShow(key) })
	noticeStat(r, stat.KindShow)
}

// BudgetClick сразу отдаёт 302 на target_url креатива. URL из запроса не берём.
func BudgetClick(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("ping") == "1" {
		w.WriteHeader(http.StatusNoContent)
	} else {
		redirectLanding(w, r)
	}
	flush(w)
	dispatch(r, func(b *budget.Book, key budget.Key) { b.CommitClick(key) })
	noticeStat(r, stat.KindClick)
}

// BudgetOpen сразу 302 на посадку и коммитит показ или клик по модели оплаты.
func BudgetOpen(w http.ResponseWriter, r *http.Request) {
	redirectLanding(w, r)
	flush(w)
	dispatch(r, func(b *budget.Book, key budget.Key) {
		commitByPayment(b, key, paymentOf(r, b, key))
	})
	if r.URL.Query().Get("hop") == "1" {
		return
	}
	pay := paymentOf(r, budget.Current(), noticeKey(r))
	if pay == domain.PaymentPerShow {
		stat.Notice(stat.KindShow, noticeKey(r))
		return
	}
	if pay == domain.PaymentPerClick {
		stat.Notice(stat.KindClick, noticeKey(r))
	}
}
