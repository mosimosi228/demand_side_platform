package bid

import (
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignprice"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// StampRequestPrice подставляет индивидуальную цену в копию кампании.
// На фиксированной цене копия остаётся с CPM карточки. Хранилище кампаний не меняется.
func StampRequestPrice(tr *trace.Collector, auction domain.Auction, campaign domain.Campaign, req *openrtb2.BidRequest) domain.Campaign {
	if !auction.FixedPrice {
		campaign.CPM = requestPrice(campaign, req)
	}
	if tr != nil {
		tr.NoteBid(campaign.BitID, campaign.CPM)
	}
	return campaign
}

func requestPrice(campaign domain.Campaign, req *openrtb2.BidRequest) float64 {
	if req == nil {
		return campaign.CPM
	}
	traffic := bidrequest.TrafficOf(req)
	if traffic.SiteID == "" {
		return campaign.CPM
	}
	if price, ok := campaignprice.Lookup(campaign.BitID, traffic.SiteID, traffic.SpotID); ok {
		return price
	}
	return campaign.CPM
}
