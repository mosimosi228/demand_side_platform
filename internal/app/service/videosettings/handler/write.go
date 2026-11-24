package handler

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/videosettings/command"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

// Register вешает запись настроек video.
func Register(b *eventbuslocal.Bus) {
	b.RegisterWork(domain.EntityVideoCreativeSettings, func(ctx context.Context, msg eventbus.Message) (any, error) {
		switch op, _ := msg.Meta[domain.MetaOp].(string); op {
		case domain.OpCreate:
			return create(ctx, b, msg)
		case domain.OpUpdate:
			return update(ctx, b, msg)
		case domain.OpDelete:
			return remove(ctx, b, msg)
		default:
			return nil, fmt.Errorf("video_creative_settings: unknown op")
		}
	})
}

func create(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("video_creative_settings: bad input")
	}
	row, err := db.Q.CreateVideoCreativeSettings(ctx, mapping.CreateVideoCreativeSettingsParams{
		CreativeID:  in.CreativeID,
		VastUrl:     in.VastURL,
		MimeTypes:   in.MimeTypes,
		Duration:    in.Duration,
		Width:       in.Width,
		Height:      in.Height,
		SkipAfter:   in.SkipAfter,
		RedirectUrl: in.RedirectURL,
		IsVpaid:     in.IsVPAID,
		Pixels:      in.Pixels,
		Placement:   in.Placement,
		Linearity:   in.Linearity,
		StartDelay:  in.StartDelay,
		PodSeq:      in.PodSeq,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityVideoCreativeSettings, EntityID: in.CreativeID})
	return row, nil
}

func update(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.CreateInput)
	if !ok {
		return nil, errors.New("video_creative_settings: bad input")
	}
	row, err := db.Q.UpdateVideoCreativeSettings(ctx, mapping.UpdateVideoCreativeSettingsParams{
		CreativeID:  in.CreativeID,
		VastUrl:     in.VastURL,
		MimeTypes:   in.MimeTypes,
		Duration:    in.Duration,
		Width:       in.Width,
		Height:      in.Height,
		SkipAfter:   in.SkipAfter,
		RedirectUrl: in.RedirectURL,
		IsVpaid:     in.IsVPAID,
		Pixels:      in.Pixels,
		Placement:   in.Placement,
		Linearity:   in.Linearity,
		StartDelay:  in.StartDelay,
		PodSeq:      in.PodSeq,
	})
	if err != nil {
		return nil, db.MapRead(db.MapWrite(err))
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityVideoCreativeSettings, EntityID: in.CreativeID})
	return row, nil
}

func remove(ctx context.Context, b *eventbuslocal.Bus, msg eventbus.Message) (any, error) {
	in, ok := msg.Meta[domain.MetaInput].(command.DeleteInput)
	if !ok {
		return nil, errors.New("video_creative_settings: bad input")
	}
	n, err := db.Q.DeleteVideoCreativeSettings(ctx, in.CreativeID)
	if err = db.Removed(n, err); err != nil {
		return nil, err
	}
	if err := campaignstore.Reload(ctx); err != nil {
		return nil, err
	}
	b.Fanout(eventbus.Message{Entity: domain.EntityVideoCreativeSettings, EntityID: in.CreativeID})
	return true, nil
}
