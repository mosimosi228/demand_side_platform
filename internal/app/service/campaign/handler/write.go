package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register binds campaign writes.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityCampaign, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("campaign: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	row, err := db.Q.CreateCampaign(ctx, mapping.CreateCampaignParams{
		Title:                in.Title,
		Format:               in.Format,
		Status:               in.Status,
		PaymentModel:         in.PaymentModel,
		CreativeRotationType: in.CreativeRotationType,
		Categories:           in.Categories,
		OwnerID:              &in.OwnerID,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: row.ID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.UpdateInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	var row *mapping.Campaign
	var err error
	if in.Any {
		row, err = db.Q.UpdateCampaignAny(ctx, mapping.UpdateCampaignAnyParams{
			ID:                   in.ID,
			Title:                in.Title,
			Format:               in.Format,
			Status:               in.Status,
			PaymentModel:         in.PaymentModel,
			CreativeRotationType: in.CreativeRotationType,
			Categories:           in.Categories,
			OwnerID:              &in.OwnerID,
		})
	} else {
		row, err = db.Q.UpdateCampaign(ctx, mapping.UpdateCampaignParams{
			ID:                   in.ID,
			Title:                in.Title,
			Format:               in.Format,
			Status:               in.Status,
			PaymentModel:         in.PaymentModel,
			CreativeRotationType: in.CreativeRotationType,
			Categories:           in.Categories,
			OwnerID:              &in.OwnerID,
		})
	}
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("campaign: bad input")
	}
	n, err := db.Q.DeleteCampaign(ctx, mapping.DeleteCampaignParams{ID: in.ID, OwnerID: in.OwnerID})
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityCampaign, EntityID: in.ID})
	return true, nil
}
