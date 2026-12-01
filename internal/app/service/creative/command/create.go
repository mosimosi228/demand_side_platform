package command

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — новый креатив.
type CreateInput struct {
	CampaignID uuid.UUID
	Status     mapping.StatusType
	Weight     int32
	StartAt    time.Time
	EndAt      *time.Time
	TargetURL  string
	Adomain    []string
	Name       string
	Positions  []int32
}

// Create сохраняет креатив и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.CampaignsCreative, error) {
	in.Name = strings.TrimSpace(in.Name)
	if len(in.Positions) == 0 {
		in.Positions = []int32{0}
	}
	if in.CampaignID == uuid.Nil || !in.Status.Valid() || in.Weight < 1 || strings.TrimSpace(in.TargetURL) == "" {
		return nil, fmt.Errorf("%w: creative", domain.ErrValidation)
	}
	if in.EndAt != nil && !in.EndAt.After(in.StartAt) {
		return nil, fmt.Errorf("%w: end_at", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCreative,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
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
