package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/campaign/query"
	limitquery "ad-network/demand/internal/app/service/campaignlimit/query"
	"ad-network/demand/internal/domain"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/http_processor"
)

// GetCampaignBudget показывает, сколько уже занято из лимитов кампании.
func GetCampaignBudget(w http.ResponseWriter, r *http.Request) {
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
	var row *mapping.Campaign
	if seeAll {
		row, err = query.GetAny(r.Context(), id)
	} else {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		row, err = query.Get(r.Context(), id, caller)
	}
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	c, found := campaignstore.ByID(id)
	if !found {
		c.ID = id
		c.Title = row.Title.String
		lims, err := limitquery.List(r.Context(), id)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		c.Limits = limitsOf(lims)
	}
	answer.JSON(w, r, budget.View(r.Context(), c))
}

func limitsOf(rows []*mapping.CampaignLimit) domain.Limits {
	var lim domain.Limits
	for _, l := range rows {
		if l == nil {
			continue
		}
		switch l.LimitType {
		case mapping.LimitTypeMoneyDay:
			lim.MoneyDay = l.LimitValue
			lim.Set |= domain.LimitMoneyDay
		case mapping.LimitTypeShowDay:
			lim.ShowDay = l.LimitValue
			lim.Set |= domain.LimitShowDay
		case mapping.LimitTypeClickDay:
			lim.ClickDay = l.LimitValue
			lim.Set |= domain.LimitClickDay
		case mapping.LimitTypeMoneyAll:
			lim.MoneyAll = l.LimitValue
			lim.Set |= domain.LimitMoneyAll
		case mapping.LimitTypeClickAll:
			lim.ClickAll = l.LimitValue
			lim.Set |= domain.LimitClickAll
		case mapping.LimitTypeShowAll:
			lim.ShowAll = l.LimitValue
			lim.Set |= domain.LimitShowAll
		}
	}
	return lim
}
