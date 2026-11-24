package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaignlist/command"
	"ad-network/demand/internal/app/service/campaignlist/query"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaignList вставляет одно значение вайтлиста или блеклиста.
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
	values := []string{req.Value}
	if req.Type == string(mapping.CampaignListTypeIp) {
		values, err = domain.CompressIPLines([]string{req.Value})
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		if len(values) == 0 {
			answer.Err(w, r, domain.ErrValidation)
			return
		}
	}
	var row *mapping.CampaignList
	for _, value := range values {
		row, err = command.Create(r.Context(), command.CreateInput{
			CampaignID: campaignID,
			Kind:       req.Kind,
			Type:       req.Type,
			Value:      value,
		})
		if err != nil {
			answer.Err(w, r, err)
			return
		}
	}
	answer.SendCreated(w, r, row, nil)
}

// ListCampaignLists возвращает строки списков кампании.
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

// DeleteCampaignList удаляет одно значение.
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
