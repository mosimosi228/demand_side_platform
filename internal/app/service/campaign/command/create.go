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

// CreateInput — новая кампания.
type CreateInput struct {
	Title                pgtype.Text
	Format               mapping.FormatType
	Status               mapping.StatusType
	PaymentModel         mapping.PaymentModelType
	CreativeRotationType mapping.CreativeRotationType
	CPM                  float64
	Categories           []mapping.IabCategoryType
	OwnerID              uuid.UUID
}

// Create сохраняет кампанию и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.Campaign, error) {
	if err := domain.RejectCampaignBid(in.CPM, 0); err != nil {
		return nil, err
	}
	if in.OwnerID == uuid.Nil || !in.Format.Valid() || !in.Status.Valid() || !in.PaymentModel.Valid() || !in.CreativeRotationType.Valid() {
		return nil, fmt.Errorf("%w: campaign enum", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaign,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.Campaign)
	if !ok || row == nil {
		return nil, errors.New("campaign: empty result")
	}
	return row, nil
}
