package bid

import (
	"fmt"
	"math/rand/v2"

	"ad-network/demand/internal/app/service/auction/trace"
)

// CPMShares — вероятность каждой кампании по её CPM. Нулевой или отрицательный CPM — нулевой вес.
// Если ни у кого нет положительного CPM, шансы равные.
func CPMShares(cpms []float64) []float64 {
	shares := make([]float64, len(cpms))
	if len(cpms) == 0 {
		return shares
	}
	var sum float64
	for _, v := range cpms {
		if v > 0 {
			sum += v
		}
	}
	if sum <= 0 {
		eq := 1 / float64(len(cpms))
		for i := range shares {
			shares[i] = eq
		}
		return shares
	}
	for i, v := range cpms {
		if v > 0 {
			shares[i] = v / sum
		}
	}
	return shares
}

// PickWeightedCPM выбирает индекс с вероятностью, пропорциональной CPM.
func PickWeightedCPM(cpms []float64) int {
	if len(cpms) <= 1 {
		return 0
	}
	var sum float64
	for _, v := range cpms {
		if v > 0 {
			sum += v
		}
	}
	if sum <= 0 {
		return PickIndex(len(cpms))
	}
	roll := rand.Float64() * sum
	var acc float64
	last := 0
	for i, v := range cpms {
		if v <= 0 {
			continue
		}
		acc += v
		last = i
		if roll < acc {
			return i
		}
	}
	return last
}

// RecordDraw пишет шансы и причины отсева для взвешенного выбора с трассировкой. На горячем пути — no-op.
func RecordDraw(tr *trace.Collector, bits []uint32, shares []float64, winner int) {
	if tr == nil || len(bits) == 0 {
		return
	}
	chances := make([]trace.Chance, len(bits))
	for i, bitID := range bits {
		share := 0.0
		if i < len(shares) {
			share = shares[i]
		}
		chances[i] = trace.Chance{CampaignRef: trace.RefOf(bitID), Chance: share}
	}
	tr.SetChances(chances)
	winnerShare := 0.0
	if winner >= 0 && winner < len(shares) {
		winnerShare = shares[winner]
	}
	winnerLabel := ""
	if winner >= 0 && winner < len(chances) {
		winnerLabel = chances[winner].Title
		if winnerLabel == "" {
			winnerLabel = chances[winner].CampaignID.String()
		}
	}
	tr.SetReason(fmt.Sprintf("Выпала кампания «%s» с шансом %s среди %d", winnerLabel, percent(winnerShare), len(bits)))
	for i, bitID := range bits {
		if i == winner {
			continue
		}
		share := 0.0
		if i < len(shares) {
			share = shares[i]
		}
		reason := fmt.Sprintf("Шанс %s, выпала кампания «%s» (%s)", percent(share), winnerLabel, percent(winnerShare))
		tr.Drop(bitID, reason)
		if bitID == tr.TargetBitID {
			tr.SetReason(reason)
		}
	}
}

func percent(share float64) string {
	return fmt.Sprintf("%.1f%%", share*100)
}

// DropBelowFloor записывает промах порога CPM. Сообщает, снята ли кампания.
func DropBelowFloor(tr *trace.Collector, bitID uint32, cpm, minFloor float64) bool {
	if CPMOK(cpm, minFloor) {
		return false
	}
	if tr != nil {
		reason := ExplainCPM(cpm, minFloor)
		tr.Drop(bitID, reason)
		if bitID == tr.TargetBitID {
			tr.SetReason(reason)
		}
	}
	return true
}
