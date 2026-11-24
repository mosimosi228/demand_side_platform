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

// CreateInput — одно ребро таргета кампании.
type CreateInput struct {
	CampaignID uuid.UUID
	Dimension  string
	TargetFlag int64
	IsExclude  bool
}

// Create сохраняет таргет и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.CampaignTarget, error) {
	in.Dimension = strings.TrimSpace(in.Dimension)
	if in.CampaignID == uuid.Nil || in.Dimension == "" || in.TargetFlag < 0 {
		return nil, fmt.Errorf("%w: campaign target", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignTarget,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.CampaignTarget)
	if !ok || row == nil {
		return nil, errors.New("campaign_target: empty result")
	}
	return row, nil
}
