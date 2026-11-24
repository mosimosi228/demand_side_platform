package command

import (
	"context"
	"errors"
	"fmt"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/eventbus"
)

// UpdateInput заменяет полезную нагрузку ассета. Kind и type не меняются.
type UpdateInput struct {
	ID          uuid.UUID
	Position    int32
	Required    bool
	TextValue   *string
	NumberValue pgtype.Numeric
	ImageURL    *string
	ImageWidth  pgtype.Int4
	ImageHeight pgtype.Int4
	MimeType    *string
	VastURL     *string
}

// Update сохраняет полезную нагрузку ассета и возвращает строку.
func Update(ctx context.Context, in UpdateInput) (*mapping.NativeCreativeAsset, error) {
	if in.ID == uuid.Nil || in.Position < 0 {
		return nil, fmt.Errorf("%w: native asset", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeCreativeAsset,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.NativeCreativeAsset)
	if !ok || row == nil {
		return nil, errors.New("native_creative_asset: empty result")
	}
	return row, nil
}
