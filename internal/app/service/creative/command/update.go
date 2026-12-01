package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// UpdateInput заменяет поля доставки креатива. Кампания не меняется.
type UpdateInput struct {
	ID uuid.UUID
	CreateInput
}

// Update сохраняет креатив и возвращает строку.
func Update(ctx context.Context, in UpdateInput) (*mapping.CampaignsCreative, error) {
	in.TargetURL = strings.TrimSpace(in.TargetURL)
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Positions) == 0 {
		in.Positions = []int32{0}
	}
	if in.ID == uuid.Nil || !in.Status.Valid() || in.Weight < 1 || in.TargetURL == "" {
		return nil, fmt.Errorf("%w: creative", domain.ErrValidation)
	}
	if in.EndAt != nil && !in.EndAt.After(in.StartAt) {
		return nil, fmt.Errorf("%w: end_at", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCreative,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.CampaignsCreative)
	if !ok || row == nil {
		return nil, errors.New("creative: empty result")
	}
	return row, nil
}
