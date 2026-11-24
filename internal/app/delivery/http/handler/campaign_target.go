package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaigntarget/command"
	"ad-network/demand/internal/app/service/campaigntarget/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaignTarget вставляет ребро таргета.
func CreateCampaignTarget(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaignTarget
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
		Dimension:  req.Dimension,
		TargetFlag: req.TargetFlag,
		IsExclude:  req.IsExclude,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCampaignTargets возвращает таргеты кампании.
func ListCampaignTargets(w http.ResponseWriter, r *http.Request) {
	var req request.ListCampaignTargets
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

// DeleteCampaignTarget удаляет одно ребро.
func DeleteCampaignTarget(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaignTarget
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), campaignID, req.Dimension, req.TargetFlag))
}
