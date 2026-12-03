package request

// CampaignPriceRow — цена площадки или пары площадка+спот.
type CampaignPriceRow struct {
	SiteID string  `json:"site_id" validate:"max=1024"`
	SpotID string  `json:"spot_id" validate:"max=1024"`
	Price  float64 `json:"price"`
}

// PutCampaignPrices заменяет весь набор цен кампании.
type PutCampaignPrices struct {
	Rows []CampaignPriceRow `json:"rows" validate:"dive"`
}
