package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaignlist/command"
	"ad-network/demand/internal/app/service/campaignlist/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaignList inserts one whitelist or blacklist value.
func CreateCampaignList(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaignList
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
		Kind:       req.Kind,
		Type:       req.Type,
		Value:      req.Value,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCampaignLists returns list rows of a campaign.
func ListCampaignLists(w http.ResponseWriter, r *http.Request) {
	var req request.ListCampaignLists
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

// DeleteCampaignList removes one value.
func DeleteCampaignList(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaignList
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), command.DeleteInput{
		CampaignID: campaignID,
		Kind:       req.Kind,
		Type:       req.Type,
		Value:      req.Value,
	}))
}
