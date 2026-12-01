package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/creative/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись креативов.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCreative, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("creative: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("creative: bad input")
	}
	row, err := db.Q.CreateCreative(ctx, mapping.CreateCreativeParams{
		CampaignID: in.CampaignID,
		Status:     in.Status,
		Weight:     in.Weight,
		StartAt:    in.StartAt,
		EndAt:      in.EndAt,
		TargetUrl:  in.TargetURL,
		Adomain:    in.Adomain,
		Name:       in.Name,
		Positions:  in.Positions,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCreative, EntityID: row.ID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)
	if !ok {
		return nil, errors.New("creative: bad input")
	}
	row, err := db.Q.UpdateCreative(ctx, mapping.UpdateCreativeParams{
		ID:        in.ID,
		Status:    in.Status,
		Weight:    in.Weight,
		StartAt:   in.StartAt,
		EndAt:     in.EndAt,
		TargetUrl: in.TargetURL,
		Adomain:   in.Adomain,
		Name:      in.Name,
		Positions: in.Positions,
	})
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCreative, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("creative: bad input")
	}
	n, err := db.Q.DeleteCreative(ctx, in.ID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCreative, EntityID: in.ID})
	return true, nil
}
