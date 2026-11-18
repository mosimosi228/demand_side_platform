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

// CreateInput is a campaign limit.
type CreateInput struct {
	CampaignID uuid.UUID
	LimitType  mapping.LimitType
	LimitValue int64
}

// Create stores a limit and returns the row.
func Create(ctx context.Context, in CreateInput) (*mapping.CampaignLimit, error) {
	if in.CampaignID == uuid.Nil || !in.LimitType.Valid() || in.LimitValue < 0 {
		return nil, fmt.Errorf("%w: campaign limit", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignLimit,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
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
