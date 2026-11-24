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

// CreateInput связывает кампанию с аукционом.
type CreateInput struct {
	AuctionID  uuid.UUID
	CampaignID uuid.UUID
}

// Create сохраняет связь и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.CampaignsAuction, error) {
	if in.AuctionID == uuid.Nil || in.CampaignID == uuid.Nil {
		return nil, fmt.Errorf("%w: auction_id and campaign_id are required", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignAuction,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.CampaignsAuction)
	if !ok || row == nil {
		return nil, errors.New("campaign_auction: empty result")
	}
	return row, nil
}
