package domain

import (
	"fmt"
	"math"
)

// MinCampaignCPM — нижняя ставка кампании. Floor аукциона может быть ниже, ставка кампании нет.
const MinCampaignCPM = 0.001

// CampaignCPMStep — шаг ставки кампании и индивидуальной цены.
const CampaignCPMStep = 0.0001

// RejectCampaignBid отвергает цену ниже 0.001, не на шаге 0.0001 или ниже floor.
// floor не выше минимума кампании сам по себе ставку не режет.
func RejectCampaignBid(price, floor float64) error {
	if math.IsNaN(price) || math.IsInf(price, 0) || price < MinCampaignCPM || !onCampaignStep(price) {
		return fmt.Errorf("%w: ставка не ниже 0.0010 CPM, шаг 0.0001", ErrValidation)
	}
	if floor > 0 && price+1e-9 < floor {
		return fmt.Errorf("%w: ставка ниже минимальной цены аукциона %.4f", ErrValidation, floor)
	}
	return nil
}

func onCampaignStep(price float64) bool {
	scaled := price / CampaignCPMStep
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}
