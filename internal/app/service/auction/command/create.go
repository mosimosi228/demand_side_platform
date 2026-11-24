package command

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — новый аукцион.
type CreateInput struct {
	Title        pgtype.Text
	Format       mapping.FormatType
	Type         mapping.AuctionType
	Status       mapping.StatusType
	FloorPrice   float64
	IsFixedPrice bool
	PaymentModel mapping.PaymentModelType
	RateWindow   int32
	RateLimit    int32
	Categories   []mapping.IabCategoryType
	IsPrivate    bool
	ExternalID   *uuid.UUID
}

// Create сохраняет аукцион и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.Auction, error) {
	if !in.Format.Valid() || !in.Type.Valid() || !in.Status.Valid() || !in.PaymentModel.Valid() {
		return nil, fmt.Errorf("%w: auction enum", domain.ErrValidation)
	}
	if in.FloorPrice < 0 || in.RateWindow < 1 || in.RateLimit < 0 {
		return nil, fmt.Errorf("%w: auction bounds", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityAuction,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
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
