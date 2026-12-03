package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaignprice"

	"github.com/mosimosi228/kit/http_processor"
)

// GetCampaignPrices возвращает цены кампании.
func GetCampaignPrices(w http.ResponseWriter, r *http.Request) {
	id, _, ok := campaignForCaller(w, r)
	if !ok {
		return
	}
	rows, err := campaignprice.List(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if rows == nil {
		rows = []campaignprice.Row{}
	}
	answer.JSON(w, r, rows)
}

// PutCampaignPrices заменяет цены кампании.
func PutCampaignPrices(w http.ResponseWriter, r *http.Request) {
	var req request.PutCampaignPrices
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	rows, err := campaignprice.Prepare(priceRows(req.Rows))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	id, _, ok := campaignForCaller(w, r)
	if !ok {
		return
	}
	if err = campaignprice.Save(r.Context(), id, rows); err != nil {
		answer.Err(w, r, err)
		return
	}
	saved, err := campaignprice.List(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if saved == nil {
		saved = []campaignprice.Row{}
	}
	answer.JSON(w, r, saved)
}

func priceRows(in []request.CampaignPriceRow) []campaignprice.Row {
	out := make([]campaignprice.Row, len(in))
	for i, row := range in {
		out[i] = campaignprice.Row{SiteID: row.SiteID, SpotID: row.SpotID, Price: row.Price}
	}
	return out
}
