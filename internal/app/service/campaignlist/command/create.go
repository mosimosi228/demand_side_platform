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

// CreateInput — одно значение вайтлиста или блеклиста.
type CreateInput struct {
	CampaignID uuid.UUID
	Kind       string
	Type       string
	Value      string
}

// Create сохраняет строку списка и возвращает её.
func Create(ctx context.Context, in CreateInput) (*mapping.CampaignList, error) {
	in.Value = strings.TrimSpace(in.Value)
	if in.CampaignID == uuid.Nil || in.Value == "" || !validKind(in.Kind) || !validType(in.Type) {
		return nil, fmt.Errorf("%w: campaign list", domain.ErrValidation)
	}
	if in.Type == string(mapping.CampaignListTypeIp) {
		lines, err := domain.CompressIPLines([]string{in.Value})
		if err != nil {
			return nil, err
		}
		if len(lines) != 1 {
			return nil, fmt.Errorf("%w: IP-диапазон сохраняется отдельными CIDR", domain.ErrValidation)
		}
		in.Value = lines[0]
	}
	res, err := bus.Submit(ctx, eventbus.Message{
		Entity: domain.EntityCampaignList,
		Meta: map[string]any{
			domain.MetaOp:    domain.OpCreate,
			domain.MetaInput: in,
		},
	})
	if err != nil {
		return nil, err
	}
	row, ok := res.(*mapping.CampaignList)
	if !ok || row == nil {
		return nil, errors.New("campaign_list: empty result")
	}
	return row, nil
}

func validKind(kind string) bool {
	return kind == string(mapping.CampaignListKindWhitelist) || kind == string(mapping.CampaignListKindBlacklist)
}

func validType(listType string) bool {
	switch mapping.CampaignListType(listType) {
	case mapping.CampaignListTypeIp, mapping.CampaignListTypeSite, mapping.CampaignListTypeSpot, mapping.CampaignListTypeDomain, mapping.CampaignListTypeSource, mapping.CampaignListTypeBundle, mapping.CampaignListTypeKeyword:
		return true
	default:
		return false
	}
}
