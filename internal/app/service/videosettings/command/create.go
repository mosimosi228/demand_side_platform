package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/app/service/vastfetch"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — настройки video-креатива.
type CreateInput struct {
	CreativeID  uuid.UUID
	VastURL     string
	MimeTypes   []string
	Duration    pgtype.Int4
	Width       pgtype.Int4
	Height      pgtype.Int4
	SkipAfter   int32
	RedirectURL *string
	IsVPAID     bool
	Pixels      json.RawMessage
	Placement   int32
	Linearity   int32
	StartDelay  int32
	PodSeq      int32
}

// Create сохраняет настройки video и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.VideoCreativeSetting, error) {
	if err := prepare(ctx, &in); err != nil {
		return nil, err
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityVideoCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.VideoCreativeSetting)
	if !ok || row == nil {
		return nil, errors.New("video_creative_settings: empty result")
	}
	return row, nil
}

func prepare(ctx context.Context, in *CreateInput) error {
	in.VastURL = strings.TrimSpace(in.VastURL)
	if err := validVideo(*in); err != nil {
		return err
	}
	if len(in.Pixels) > 0 && !json.Valid(in.Pixels) {
		return fmt.Errorf("%w: pixels", domain.ErrValidation)
	}
	return fillFromVast(ctx, in)
}

func fillFromVast(ctx context.Context, in *CreateInput) error {
	if vastfetch.IsUploadURL(in.VastURL) {
		in.IsVPAID = false
		return nil
	}
	info, err := vastfetch.Load(ctx, in.VastURL)
	if err != nil {
		return err
	}
	in.MimeTypes = info.Mimes
	in.Duration = int4From(info.Duration)
	in.Width = int4From(info.Width)
	in.Height = int4From(info.Height)
	in.IsVPAID = info.VPAID
	return nil
}

func int4From(v int32) pgtype.Int4 {
	if v <= 0 {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: v, Valid: true}
}

func validVideo(in CreateInput) error {
	if in.CreativeID == uuid.Nil || in.VastURL == "" || in.SkipAfter < 0 || in.Placement < 1 || in.Placement > 5 || (in.Linearity != 1 && in.Linearity != 2) {
		return fmt.Errorf("%w: video settings", domain.ErrValidation)
	}
	if in.RedirectURL != nil && strings.TrimSpace(*in.RedirectURL) != "" && !bid.TemplateURL(*in.RedirectURL) {
		return fmt.Errorf("%w: redirect_url", domain.ErrValidation)
	}
	return nil
}
