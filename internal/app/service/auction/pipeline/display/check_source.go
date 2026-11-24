package display

import (
	"context"
	"fmt"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/source"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
)

// CheckSource resolves the request source into the dictionary without stopping campaigns that have no source lists.
func CheckSource(ctx context.Context, displayAuction *Auction) error {
	ext := bidrequest.SourceOf(displayAuction.BidRequest)
	tr := trace.From(ctx)

	if ext.ID == "" {
		displayAuction.Source = domain.Source{}
		if tr != nil {
			tr.SetReason("source.ext.id не передан — кампании без списка источников проходят")
		}
		return nil
	}

	if tr != nil {
		row, found, err := source.Lookup(ctx, ext.ID)
		if err != nil {
			return err
		}
		if !found {
			displayAuction.Source = domain.Source{}
			tr.SetReason(fmt.Sprintf("Источник «%s» отсутствует в словаре (в тесте новые записи не создаются) — кампании без списка источников проходят", ext.ID))
			return nil
		}
		displayAuction.Source = row
		if row.Status != domain.StatusActive {
			tr.SetReason(fmt.Sprintf("Источник «%s» имеет статус %s — кампании без списка источников проходят, вайтлист по источнику требует active", row.SourceID, trace.StatusLabel(row.Status)))
		}
		return nil
	}

	row, err := source.Resolve(ctx, ext.ID, ext.Name)
	if err != nil {
		return err
	}

	displayAuction.Source = row

	return nil
}
