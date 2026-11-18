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

// CreateInput is one native asset on a creative.
type CreateInput struct {
	CreativeID  uuid.UUID
	AssetTypeID uuid.UUID
	Kind        mapping.NativeAssetKind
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

// Create stores an asset and returns the row.
func Create(ctx context.Context, in CreateInput) (*mapping.NativeCreativeAsset, error) {
	if in.CreativeID == uuid.Nil || in.AssetTypeID == uuid.Nil || !in.Kind.Valid() || in.Position < 0 {
		return nil, fmt.Errorf("%w: native asset", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeCreativeAsset,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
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
