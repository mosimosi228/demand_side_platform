package command

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/bid"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbus"
)

// CreateInput — настройки URL-креатива.
type CreateInput struct {
	CreativeID  uuid.UUID
	RedirectURL string
	TabBehavior mapping.TabBehaviorType
}

// Create сохраняет настройки URL и возвращает строку.
func Create(ctx context.Context, in CreateInput) (*mapping.UrlCreativeSetting, error) {
	in.RedirectURL = strings.TrimSpace(in.RedirectURL)
	if in.CreativeID == uuid.Nil || in.RedirectURL == "" || !in.TabBehavior.Valid() || !bid.TemplateURL(in.RedirectURL) {
		return nil, fmt.Errorf("%w: url settings", domain.ErrValidation)
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityURLCreativeSettings,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.UrlCreativeSetting)
	if !ok || row == nil {
		return nil, errors.New("url_creative_settings: empty result")
	}
	return row, nil
}
