package campaignprice

import (
	"context"

	"ad-network/demand/internal/infra/db"
)

// Reload читает все цены и подменяет набор в памяти. На bid path не вызывается.
func Reload(ctx context.Context) error {
	if db.Q == nil {
		Replace(nil)
		return nil
	}
	rows, err := db.Q.ListCampaignPrices(ctx)
	if err != nil {
		return err
	}
	next := map[uint32]map[string]map[string]float64{}
	for _, row := range rows {
		if row == nil || row.BitID < 0 || row.SiteID == "" {
			continue
		}
		bitID := uint32(row.BitID)
		sites := next[bitID]
		if sites == nil {
			sites = map[string]map[string]float64{}
			next[bitID] = sites
		}
		prices := sites[row.SiteID]
		if prices == nil {
			prices = map[string]float64{}
			sites[row.SiteID] = prices
		}
		prices[row.SpotID] = row.Price
	}
	Replace(next)
	return nil
}
