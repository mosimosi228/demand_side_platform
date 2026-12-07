package handler

import (
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func TestApplyLocalWalletEvents(t *testing.T) {
	book := budget.New(budget.Defaults(), budget.NewMemory())
	budget.Set(book)
	prevLoss, prevShow, prevClick := walletLoss, walletShow, walletClick
	t.Cleanup(func() {
		budget.Set(nil)
		walletLoss, walletShow, walletClick = prevLoss, prevShow, prevClick
	})
	var got []string
	walletLoss = func(string) { got = append(got, "loss") }
	walletShow = func(_ string, _ uuid.UUID, _ uuid.UUID, payment domain.Payment, micros int64) {
		if payment != domain.PaymentPerShow || micros != 3000 {
			t.Fatalf("show %d %d", payment, micros)
		}
		got = append(got, "show")
	}
	walletClick = func(_ string, _ uuid.UUID, _ uuid.UUID, payment domain.Payment, micros int64) {
		if payment != domain.PaymentPerClick || micros != 3000 {
			t.Fatalf("click %d %d", payment, micros)
		}
		got = append(got, "click")
	}
	show := stat.BidDto{Payment: domain.PaymentPerShow, SpendMicros: 3000, CampaignID: uuid.New()}
	click := stat.BidDto{Payment: domain.PaymentPerClick, SpendMicros: 3000, CampaignID: uuid.New()}
	applyLocal("win", "bid-win", show)
	applyLocal("loss", "bid-loss", show)
	applyLocal("show", "bid-show", show)
	applyLocal("click", "bid-click", click)
	applyLocal("direct", "bid-direct-show", show)
	directClick := click
	directClick.Payment = domain.PaymentPerClick
	applyLocal("direct", "bid-direct-click", directClick)
	if len(got) != 5 || got[0] != "loss" || got[1] != "show" || got[2] != "click" || got[3] != "show" || got[4] != "click" {
		t.Fatalf("%v", got)
	}
}
