package handler

import (
	"net/http"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/creative/command"
	"ad-network/demand/internal/app/service/creative/query"
	"ad-network/demand/internal/domain"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateCreative вставляет креатив.
func CreateCreative(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCreative
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		answer.Err(w, r, errValidation("start_at"))
		return
	}
	var endAt *time.Time
	if req.EndAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.EndAt)
		if err != nil {
			answer.Err(w, r, errValidation("end_at"))
			return
		}
		endAt = &parsed
	}
	status, err := domain.NextStatus("", req.Status, false, true, false)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		CampaignID: campaignID,
		Status:     mapping.StatusType(status),
		Weight:     req.Weight,
		StartAt:    startAt,
		EndAt:      endAt,
		TargetURL:  req.TargetURL,
		Adomain:    req.Adomain,
		Name:       req.Name,
		Positions:  req.Positions,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCreatives возвращает страницу креативов кампании.
func ListCreatives(w http.ResponseWriter, r *http.Request) {
	var req request.ListCreatives
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	rows, total, err := query.List(r.Context(), campaignID, mws.Limit(r.Context()), mws.Offset(r.Context()))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Page(w, r, rows, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// GetCreative возвращает один креатив.
func GetCreative(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCreative
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := query.Get(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// UpdateCreative заменяет поля доставки креатива.
func UpdateCreative(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteCreative
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.CreateCreative
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	startAt, err := time.Parse(time.RFC3339, req.StartAt)
	if err != nil {
		answer.Err(w, r, errValidation("start_at"))
		return
	}
	var endAt *time.Time
	if req.EndAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.EndAt)
		if err != nil {
			answer.Err(w, r, errValidation("end_at"))
			return
		}
		endAt = &parsed
	}
	current, err := query.Get(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	moderate, ok := permit(w, r, "campaign.moderate_status")
	if !ok {
		return
	}
	status, err := domain.NextStatus(string(current.Status), req.Status, moderate, false, creativeKeep(current, campaignID, req, startAt, endAt))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{
		ID: id,
		CreateInput: command.CreateInput{
			CampaignID: campaignID,
			Status:     mapping.StatusType(status),
			Weight:     req.Weight,
			StartAt:    startAt,
			EndAt:      endAt,
			TargetURL:  req.TargetURL,
			Adomain:    req.Adomain,
			Name:       req.Name,
			Positions:  req.Positions,
		},
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

func creativeKeep(current *mapping.CampaignsCreative, campaignID uuid.UUID, req request.CreateCreative, start time.Time, end *time.Time) bool {
	if current.CampaignID != campaignID || !current.StartAt.Equal(start) || !sameInstant(current.EndAt, end) || !sameStrings(current.Adomain, req.Adomain) {
		return false
	}
	return true
}

func sameInstant(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

func sameStrings(a, b []string) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// DeleteCreative удаляет креатив.
func DeleteCreative(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCreative
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), id))
}
