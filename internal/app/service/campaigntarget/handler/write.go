package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/campaigntarget/command"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись таргетов кампании.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCampaignTarget, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("campaign_target: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("campaign_target: bad input")
	}
	row, err := db.Q.CreateCampaignTarget(ctx, mapping.CreateCampaignTargetParams{
		CampaignID: in.CampaignID,
		Dimension:  in.Dimension,
		TargetFlag: in.TargetFlag,
		IsExclude:  in.IsExclude,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := targetfilter.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaignTarget, EntityID: in.CampaignID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("campaign_target: bad input")
	}
	n, err := db.Q.DeleteCampaignTarget(ctx, mapping.DeleteCampaignTargetParams{
		CampaignID: in.CampaignID,
		Dimension:  in.Dimension,
		TargetFlag: in.TargetFlag,
	})
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := targetfilter.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaignTarget, EntityID: in.CampaignID})
	return true, nil
}
