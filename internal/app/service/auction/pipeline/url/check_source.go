package url

import (
	"context"

	"ad-network/demand/internal/app/service/source"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
)

// CheckSource stops the auction unless the request source is active.
func CheckSource(ctx context.Context, urlAuction *Auction) error {
	ext := bidrequest.SourceOf(urlAuction.BidRequest)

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

	urlAuction.SourceID = row.ID

	return nil
}
