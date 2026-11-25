package bid

import (
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// PickFunded выбирает индекс с весом CPM среди тех, у кого Take прошёл.
// Пустой список — -1.
func PickFunded(cpms []float64, take func(i int) bool) int {
	if len(cpms) == 0 {
		return -1
	}
	idx := make([]int, len(cpms))
	for i := range cpms {
		idx[i] = i
	}
	for len(idx) > 0 {
		local := make([]float64, len(idx))
		for i, j := range idx {
			local[i] = cpms[j]
		}
		w := PickWeightedCPM(local)
		if w < 0 || w >= len(idx) {
			return -1
		}
		i := idx[w]
		if take(i) {
			return i
		}
		idx = append(idx[:w], idx[w+1:]...)
	}
	return -1
}

// PickFundedCampaign выбирает кампанию, которая заняла лимит. Нет id запроса — нет ставки.
func PickFundedCampaign(tr *trace.Collector, req *openrtb2.BidRequest, auction domain.Auction, campaigns []domain.Campaign) int {
	if len(campaigns) == 0 {
		return -1
	}
	key, ok := budget.KeyOf(req)
	if !ok {
		if tr != nil {
			tr.SetReason("Нет id запроса или impression")
		}
		return -1
	}
	cpms := make([]float64, len(campaigns))
	bits := make([]uint32, len(campaigns))
	for i, c := range campaigns {
		cpms[i] = c.CPM
		bits[i] = c.BitID
	}
	idx := PickFunded(cpms, func(i int) bool {
		price := BidPriceOf(auction, campaigns[i].CPM)
		if price <= 0 {
			price = campaigns[i].CPM
		}
		return budget.Take(key, budget.QuoteOf(campaigns[i], price))
	})
	if idx < 0 {
		if tr != nil {
			tr.SetReason("Ни у одной кампании не хватило лимита")
		}
		return -1
	}
	if tr != nil {
		live := make([]float64, 0, len(campaigns))
		liveBits := make([]uint32, 0, len(campaigns))
		for i, c := range campaigns {
			if budget.Stopped(c.BitID) && i != idx {
				continue
			}
			live = append(live, c.CPM)
			liveBits = append(liveBits, c.BitID)
		}
		if len(live) == 0 {
			live, liveBits = cpms, bits
		}
		win := 0
		for i, bit := range liveBits {
			if bit == campaigns[idx].BitID {
				win = i
				break
			}
		}
		RecordDraw(tr, liveBits, CPMShares(live), win)
	}
	return idx
}

// PassCampaign — статус, формат, пол и локальный бит лимита.
func PassCampaign(tr *trace.Collector, bitID uint32, c domain.Campaign, found bool, a domain.Auction, req *openrtb2.BidRequest) bool {
	if !found || !CampaignOK(c, a, req) {
		if tr != nil {
			reason := ExplainCampaign(c, found, a, req)
			tr.Drop(bitID, reason)
			if bitID == tr.TargetBitID {
				tr.SetReason(reason)
			}
		}
		return false
	}
	if budget.Stopped(bitID) {
		if tr != nil {
			reason := "Кампания остановлена по лимиту"
			tr.Drop(bitID, reason)
			if bitID == tr.TargetBitID {
				tr.SetReason(reason)
			}
		}
		return false
	}
	return true
}
