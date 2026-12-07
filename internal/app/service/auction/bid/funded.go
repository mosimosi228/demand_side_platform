package bid

import (
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

const reasonNoMoney = "На счету не хватило денег"

// walletReserve — проверка кошелька. Пока процесс её не подставил, ставка не режется.
var walletReserve = func(user, campaign uuid.UUID, bidID string, payment domain.Payment, micros int64) bool {
	return true
}

// walletRelease снимает резерв, если ставка не заняла лимит.
var walletRelease = func(bidID string) {}

// UseWallet подключает кошелёк процесса. Логика денег остаётся в модуле.
func UseWallet(reserve func(user, campaign uuid.UUID, bidID string, payment domain.Payment, micros int64) bool, release func(bidID string)) {
	if reserve != nil {
		walletReserve = reserve
	}
	if release != nil {
		walletRelease = release
	}
}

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

// PickFundedCampaign выбирает кампанию, которая заняла лимит. Uuid ставки — на каждую попытку Take.
// На фиксированной цене вес каждой кампании равен 1, иначе вес — её CPM.
func PickFundedCampaign(tr *trace.Collector, auction domain.Auction, campaigns []domain.Campaign) (int, string) {
	if len(campaigns) == 0 {
		return -1, ""
	}
	cpms := make([]float64, len(campaigns))
	bits := make([]uint32, len(campaigns))
	for i, c := range campaigns {
		cpms[i] = c.CPM
		if auction.FixedPrice {
			cpms[i] = 1
		}
		bits[i] = c.BitID
	}
	bidID := ""
	moneyMiss := false
	idx := PickFunded(cpms, func(i int) bool {
		price := BidPriceOf(auction, campaigns[i].CPM)
		if price <= 0 {
			price = campaigns[i].CPM
		}
		id := uuid.NewString()
		if !budget.Take(budget.Key{ID: id}, budget.QuoteOf(campaigns[i], price)) {
			return false
		}
		micros := budget.Micros(price)
		if !walletReserve(campaigns[i].OwnerID, campaigns[i].ID, id, campaigns[i].Payment, micros) {
			budget.Release(budget.Key{ID: id})
			walletRelease(id)
			moneyMiss = true
			if tr != nil {
				tr.Drop(campaigns[i].BitID, reasonNoMoney)
			}
			return false
		}
		bidID = id
		return true
	})
	if idx < 0 {
		if tr != nil {
			if moneyMiss {
				tr.SetReason(reasonNoMoney)
			} else {
				tr.SetReason("Ни у одной кампании не хватило лимита")
			}
		}
		return -1, ""
	}
	if tr != nil {
		live := make([]float64, 0, len(campaigns))
		liveBits := make([]uint32, 0, len(campaigns))
		for i, c := range campaigns {
			if budget.Stopped(c.BitID) && i != idx {
				continue
			}
			live = append(live, cpms[i])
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
	return idx, bidID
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
	if c.OwnerID == uuid.Nil {
		if tr != nil {
			reason := "У кампании нет владельца"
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
