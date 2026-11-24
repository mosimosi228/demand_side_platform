package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/nativesettings/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись настроек native.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityNativeCreativeSettings, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("native_creative_settings: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("native_creative_settings: bad input")
	}
	row, err := db.Q.CreateNativeCreativeSettings(ctx, mapping.CreateNativeCreativeSettingsParams{
		CreativeID:    in.CreativeID,
		NativeVersion: in.NativeVersion,
		LinkUrl:       in.LinkURL,
		Clicktrackers: in.Clicktrackers,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeSettings, EntityID: in.CreativeID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("native_creative_settings: bad input")
	}
	row, err := db.Q.UpdateNativeCreativeSettings(ctx, mapping.UpdateNativeCreativeSettingsParams{
		CreativeID:    in.CreativeID,
		NativeVersion: in.NativeVersion,
		LinkUrl:       in.LinkURL,
		Clicktrackers: in.Clicktrackers,
	})
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeSettings, EntityID: in.CreativeID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("native_creative_settings: bad input")
	}
	n, err := db.Q.DeleteNativeCreativeSettings(ctx, in.CreativeID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityNativeCreativeSettings, EntityID: in.CreativeID})
	return true, nil
}
