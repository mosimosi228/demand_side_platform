package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaign/query"
	"ad-network/demand/internal/app/service/campaignbuy"

	"github.com/mosimosi228/kit/http_processor"
)

// CheckCampaignBuy сообщает, может ли кампания покупать.
func CheckCampaignBuy(w http.ResponseWriter, r *http.Request) {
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
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return
	}
	if seeAll {
		_, err = query.GetAny(r.Context(), id)
	} else {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		_, err = query.Get(r.Context(), id, caller)
	}
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	result, err := campaignbuy.Run(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, result)
}
