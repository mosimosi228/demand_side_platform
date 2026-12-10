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

// UpdateInput заменяет кампанию.
// Any обновляет кампанию любого владельца и сохраняет OwnerID.
type UpdateInput struct {
	ID  uuid.UUID
	Any bool
	CreateInput
}

// Update сохраняет поля кампании и возвращает строку.
func Update(ctx context.Context, in UpdateInput) (*mapping.Campaign, error) {
	if err := domain.RejectCampaignBid(in.CPM, 0); err != nil {
		return nil, err
	}
	if in.ID == uuid.Nil || in.OwnerID == uuid.Nil || !in.Format.Valid() || !in.Status.Valid() || !in.PaymentModel.Valid() || !in.CreativeRotationType.Valid() {
		return nil, fmt.Errorf("%w: campaign enum", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaign,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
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
