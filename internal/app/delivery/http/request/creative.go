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
}

// Validate проверяет, что креатив заканчивается позже, чем начинается.
func (r CreateCreative) Validate() error {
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

// ListCreatives выбирает страницу кампании.
type ListCreatives struct {
	CampaignID string `query:"campaign_id" validate:"required,uuid4"`
}

// DeleteCreative — id в пути.
type DeleteCreative struct {
	ID string `param:"id" validate:"required,uuid4"`
}
