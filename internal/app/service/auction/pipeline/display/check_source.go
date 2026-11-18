package display

import (
	"context"

	"ad-network/demand/internal/app/service/source"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
)

// CheckSource stops the auction unless the request source is active.
func CheckSource(ctx context.Context, displayAuction *Auction) error {
	ext := bidrequest.SourceOf(displayAuction.BidRequest)

	if ext.ID == "" {
		return domain.ErrNoBid
	}

	row, err := source.Resolve(ctx, ext.ID, ext.Name)

	if err != nil {
		return err
	}

	if row.Status != domain.StatusActive {
		return domain.ErrNoBid
	}

	displayAuction.SourceID = row.ID

	return nil
}
