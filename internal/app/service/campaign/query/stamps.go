package query

import (
	"context"

	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/infra/db"
	"github.com/google/uuid"
)

// OwnerCreated возвращает кампании одного владельца для номера в названии.
func OwnerCreated(ctx context.Context, owner uuid.UUID) ([]command.Owned, error) {
	rows, err := db.Q.ListOwnerCampaignStamps(ctx, &owner)
	if err != nil {
		return nil, err
	}
	out := make([]command.Owned, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		out = append(out, command.Owned{ID: row.ID, CreatedAt: row.CreatedAt})
	}
	return out, nil
}
