package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/app/service/campaign/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaign inserts a campaign.
func CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaign
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	cats, err := categories(req.Categories)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		Title:                textOf(req.Title),
		Format:               mapping.FormatType(req.Format),
		Status:               mapping.StatusType(req.Status),
		PaymentModel:         mapping.PaymentModelType(req.PaymentModel),
		CreativeRotationType: mapping.CreativeRotationType(req.CreativeRotationType),
		Categories:           cats,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCampaigns returns a page of campaigns.
func ListCampaigns(w http.ResponseWriter, r *http.Request) {
	rows, total, err := query.List(r.Context(), mws.Limit(r.Context()), mws.Offset(r.Context()))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Page(w, r, rows, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// DeleteCampaign removes a campaign.
func DeleteCampaign(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaign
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
