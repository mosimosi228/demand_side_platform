package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — код ассета конкретного аукциона.
type CreateInput struct {
	AuctionID uuid.UUID
	Code      int32
	Kind      mapping.NativeAssetKind
	Name      string
}

// Create сохраняет код 500 и выше и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.NativeAssetType, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.AuctionID == uuid.Nil || in.Code < 500 || !in.Kind.Valid() || in.Name == "" {
		return nil, fmt.Errorf("%w: native asset type", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeAssetType,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.NativeAssetType)
	if !ok || row == nil {
		return nil, errors.New("native_asset_type: empty result")
	}
	return row, nil
}
