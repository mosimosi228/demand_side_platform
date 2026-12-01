package query

import (
	"context"

	"ad-network/demand/internal/app/service/auction/command"
	"ad-network/demand/internal/infra/db"
)

// Stamps возвращает все аукционы системы для номера в названии.
func Stamps(ctx context.Context) ([]command.Stamp, error) {
	rows, err := db.Q.ListAuctionStamps(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]command.Stamp, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, command.Stamp{ID: row.ID, CreatedAt: row.CreatedAt})
	}
	return out, nil
}
