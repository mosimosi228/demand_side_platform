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

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCreative inserts a creative.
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
	status, err := domain.NextStatus("", req.Status, false, true)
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
	})
	answer.SendCreated(w, r, row, err)
}

// ListCreatives returns a page of creatives for a campaign.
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

// GetCreative returns one creative.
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

// UpdateCreative replaces delivery fields of a creative.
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
	status, err := domain.NextStatus(string(current.Status), req.Status, moderate, false)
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
		},
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteCreative removes a creative.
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
