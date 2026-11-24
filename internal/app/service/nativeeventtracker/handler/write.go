package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/nativeeventtracker/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись native-трекеров событий.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityNativeCreativeEventtracker, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("native_creative_eventtracker: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("native_creative_eventtracker: bad input")
	}
	row, err := db.Q.CreateNativeCreativeEventtracker(ctx, mapping.CreateNativeCreativeEventtrackerParams{
		CreativeID: in.CreativeID,
		Event:      in.Event,
		Method:     in.Method,
		Url:        in.URL,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeEventtracker, EntityID: row.ID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("native_creative_eventtracker: bad input")
	}
	n, err := db.Q.DeleteNativeCreativeEventtracker(ctx, in.ID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeEventtracker, EntityID: in.ID})
	return true, nil
}
