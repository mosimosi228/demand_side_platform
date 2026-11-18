package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaignauction/command"
	"ad-network/demand/internal/app/service/campaignauction/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaignAuction links a campaign to an auction.
func CreateCampaignAuction(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaignAuction
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	auctionID, err := parseUUID(req.AuctionID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{AuctionID: auctionID, CampaignID: campaignID})
	answer.SendCreated(w, r, row, err)
}

// ListCampaignAuctions returns links for an auction or a campaign.
func ListCampaignAuctions(w http.ResponseWriter, r *http.Request) {
	var req request.ListCampaignAuctions
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if req.AuctionID != "" {
		id, err := parseUUID(req.AuctionID)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		rows, err := query.ListByAuction(r.Context(), id)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		answer.JSON(w, r, rows)
		return
	}
	id, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	rows, err := query.ListByCampaign(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// DeleteCampaignAuction removes a link.
func DeleteCampaignAuction(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaignAuction
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	auctionID, err := parseUUID(req.AuctionID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	campaignID, err := parseUUID(req.CampaignID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), auctionID, campaignID))
}
