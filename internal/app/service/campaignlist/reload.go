package campaignlist

import (
	"context"

	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
)

// Reload читает все списки кампаний и подменяет набор в памяти.
func Reload(ctx context.Context) error {
	if db.Q == nil {
		Replace(nil)
		return nil
	}

	rows, err := db.Q.ListCampaignLists(ctx)

	if err != nil {
		return err
	}

	next := map[uint32]campaignLists{}

	for _, row := range rows {
		if row == nil || row.BitID < 0 {
			continue
		}

		bitID := uint32(row.BitID)
		lists := next[bitID]

		if lists.white == nil {
			lists.white = map[domain.ListType][]string{}
			lists.black = map[domain.ListType][]string{}
		}

		listType := typeOf(row.Type)

		switch row.Kind {
		case mapping.CampaignListKindWhitelist:
			lists.white[listType] = append(lists.white[listType], row.Value)
		case mapping.CampaignListKindBlacklist:
			lists.black[listType] = append(lists.black[listType], row.Value)
		}

		next[bitID] = lists
	}

	Replace(next)

	return nil
}

func typeOf(listType mapping.CampaignListType) domain.ListType {
	switch listType {
	case mapping.CampaignListTypeIp:
		return domain.ListIP
	case mapping.CampaignListTypeSite:
		return domain.ListSite
	case mapping.CampaignListTypeSpot:
		return domain.ListSpot
	case mapping.CampaignListTypeDomain:
		return domain.ListDomain
	case mapping.CampaignListTypeSource:
		return domain.ListSource
	case mapping.CampaignListTypeBundle:
		return domain.ListBundle
	case mapping.CampaignListTypeKeyword:
		return domain.ListKeyword
	default:
		return 0
	}
}
