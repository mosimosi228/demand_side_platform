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

// UpdateInput меняет сохранённое значение лимита.
type UpdateInput struct {
	ID         uuid.UUID
	LimitValue int64
}

// Update сохраняет новое значение лимита.
func Update(ctx context.Context, in UpdateInput) (*mapping.CampaignLimit, error) {
	if in.ID == uuid.Nil || in.LimitValue < 0 {
		return nil, fmt.Errorf("%w: campaign limit", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignLimit,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.CampaignLimit)
	if !ok || row == nil {
		return nil, errors.New("campaign_limit: empty result")
	}
	return row, nil
}
