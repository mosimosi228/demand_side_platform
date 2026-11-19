package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaignlimit/command"
	"ad-network/demand/internal/app/service/campaignlimit/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaignLimit inserts a limit.
func CreateCampaignLimit(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaignLimit
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		CampaignID: campaignID,
		LimitType:  mapping.LimitType(req.LimitType),
		LimitValue: req.LimitValue,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCampaignLimits returns limits of a campaign.
func ListCampaignLimits(w http.ResponseWriter, r *http.Request) {
	var req request.ListCampaignLimits
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	rows, err := query.List(r.Context(), campaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// UpdateCampaignLimit changes a limit value.
func UpdateCampaignLimit(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteCampaignLimit
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.UpdateCampaignLimit
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{ID: id, LimitValue: req.LimitValue})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteCampaignLimit removes a limit.
func DeleteCampaignLimit(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaignLimit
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
