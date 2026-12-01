package request

import (
	"fmt"
	"time"
)

// CreateCreative — новый креатив.
type CreateCreative struct {
	CampaignID string   `json:"campaign_id" validate:"required,uuid4"`
	Status     string   `json:"status" validate:"required,oneof=active inactive blocked deleted moderated"`
	Weight     int32    `json:"weight" validate:"required,gte=1"`
	StartAt    string   `json:"start_at" validate:"required,datetime=2006-01-02T15:04:05Z07:00"`
	EndAt      string   `json:"end_at" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
	TargetURL  string   `json:"target_url" validate:"required"`
	Adomain    []string `json:"adomain"`
	Name       string   `json:"name"`
	Positions  []int32  `json:"positions"`
}

// Validate проверяет, что креатив заканчивается позже, чем начинается.
func (r CreateCreative) Validate() error {
	if err := positionsOK(r.Positions); err != nil {
		return err
	}
	if r.EndAt == "" {
		return nil
	}
	start, err := time.Parse(time.RFC3339, r.StartAt)
	if err != nil {
		return fmt.Errorf("start_at: invalid time")
	}
	end, err := time.Parse(time.RFC3339, r.EndAt)
	if err != nil {
		return fmt.Errorf("end_at: invalid time")
	}
	if !end.After(start) {
		return fmt.Errorf("end_at: must be after start_at")
	}
	return nil
}

func positionsOK(positions []int32) error {
	seen := map[int32]struct{}{}
	for _, pos := range positions {
		if pos < 0 || pos > 17 {
			return fmt.Errorf("positions: 0-17")
		}
		if _, ok := seen[pos]; ok {
			return fmt.Errorf("positions: duplicate")
		}
		seen[pos] = struct{}{}
	}
	return nil
}

// ListCreatives выбирает страницу кампании.
type ListCreatives struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// DeleteCreative — id в пути.
type DeleteCreative struct {
	ID string `param:"id" validate:"required,uuid4"`
}
