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

// UpdateInput переименовывает код ассета, принадлежащий аукциону.
type UpdateInput struct {
	ID   uuid.UUID
	Name string
}

// Update сохраняет новое имя. Общие коды IAB не обновляются.
func Update(ctx context.Context, in UpdateInput) (*mapping.NativeAssetType, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.ID == uuid.Nil || in.Name == "" {
		return nil, fmt.Errorf("%w: native asset type", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityNativeAssetType,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpUpdate,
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
