package handler

import (
	"net/http"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/creative/command"
	"ad-network/demand/internal/app/service/creative/query"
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
	row, err := command.Create(r.Context(), command.CreateInput{
		CampaignID: campaignID,
		Status:     mapping.StatusType(req.Status),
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
