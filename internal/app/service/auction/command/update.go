package command

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// UpdateInput replaces an auction.
type UpdateInput struct {
	ID uuid.UUID
	CreateInput
}

// Update stores the auction fields and returns the row.
func Update(ctx context.Context, in UpdateInput) (*mapping.Auction, error) {
	if in.ID == uuid.Nil || !in.Format.Valid() || !in.Type.Valid() || !in.Status.Valid() || !in.PaymentModel.Valid() {
		return nil, fmt.Errorf("%w: auction enum", domain.ErrValidation)
	}
	if in.FloorPrice < 0 || in.RateWindow < 1 || in.RateLimit < 0 {
		return nil, fmt.Errorf("%w: auction bounds", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityAuction,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.Auction)
	if !ok || row == nil {
		return nil, errors.New("auction: empty result")
	}
	return row, nil
}
