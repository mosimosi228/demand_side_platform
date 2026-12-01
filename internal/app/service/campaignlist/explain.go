package campaignlist

import (
	"fmt"
	"strings"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
)

var listTypeOrder = []domain.ListType{
	domain.ListIP,
	domain.ListSite,
	domain.ListSpot,
	domain.ListDomain,
	domain.ListSource,
	domain.ListBundle,
	domain.ListKeyword,
}

func listTypeLabel(t domain.ListType) string {
	switch t {
	case domain.ListIP:
		return "IP"
	case domain.ListSite:
		return "Площадка (site/app id)"
	case domain.ListSpot:
		return "Спот (imp.tagid)"
	case domain.ListDomain:
		return "Домен"
	case domain.ListSource:
		return "Источник"
	case domain.ListBundle:
		return "Bundle (app.bundle)"
	case domain.ListKeyword:
		return "Ключевые слова"
	default:
		return "Список"
	}
}

func requestValueLabel(t domain.ListType, traffic bidrequest.Traffic, src domain.Source) string {
	switch t {
	case domain.ListIP:
		if !traffic.HasIP {
			return "не передан"
		}
		return traffic.IP.String()
	case domain.ListSite:
		if traffic.SiteID == "" {
			return "не передан"
		}
		return traffic.SiteID
	case domain.ListSpot:
		if traffic.SpotID == "" {
			return "не передан"
		}
		return traffic.SpotID
	case domain.ListDomain:
		if traffic.Domain == "" {
			return "не передан"
		}
		return traffic.Domain
	case domain.ListBundle:
		if traffic.Bundle == "" {
			return "не передан"
		}
		return traffic.Bundle
	case domain.ListKeyword:
		if len(traffic.Keywords) == 0 {
			return "не переданы"
		}
		return strings.Join(traffic.Keywords, ", ")
	case domain.ListSource:
		if src.ID == uuid.Nil {
			return "не определён"
		}
		label := src.SourceID
		if label == "" {
			label = src.ID.String()
		}
		if src.Status != domain.StatusActive {
			return fmt.Sprintf("%s (статус: %s, требуется active)", label, sourceStatusLabel(src.Status))
		}
		return label
	default:
		return ""
	}
}

func sourceStatusLabel(status domain.Status) string {
	switch status {
	case domain.StatusActive:
		return "active"
	case domain.StatusInactive:
		return "inactive"
	case domain.StatusBlocked:
		return "blocked"
	case domain.StatusDeleted:
		return "deleted"
	case domain.StatusModerated:
		return "moderated"
	default:
		return "unknown"
	}
}

// ExplainAllow объясняет, почему bitID не прошёл вайтлист. Вызывается только в тестовом прогоне с трассировкой.
func ExplainAllow(bitID uint32, traffic bidrequest.Traffic, src domain.Source) string {
	lists, ok := listsOf(bitID)
	if !ok {
		return ""
	}
	var reasons []string
	for _, listType := range listTypeOrder {
		values := lists.white[listType]
		if len(values) == 0 {
			continue
		}
		if !matchesAny(listType, values, traffic, src, true) {
			reasons = append(reasons, fmt.Sprintf("%s (в запросе: %s)", listTypeLabel(listType), requestValueLabel(listType, traffic, src)))
		}
	}
	if len(reasons) == 0 {
		return ""
	}
	return "Не пройден вайтлист: " + strings.Join(reasons, "; ")
}

// ExplainDeny объясняет, почему bitID попал в блеклист. Вызывается только в тестовом прогоне с трассировкой.
func ExplainDeny(bitID uint32, traffic bidrequest.Traffic, src domain.Source) string {
	lists, ok := listsOf(bitID)
	if !ok {
		return ""
	}
	var reasons []string
	for _, listType := range listTypeOrder {
		values := lists.black[listType]
		if len(values) == 0 {
			continue
		}
		if matchesAny(listType, values, traffic, src, false) {
			reasons = append(reasons, fmt.Sprintf("%s (в запросе: %s)", listTypeLabel(listType), requestValueLabel(listType, traffic, src)))
		}
	}
	if len(reasons) == 0 {
		return ""
	}
	return "Попадание в блеклист: " + strings.Join(reasons, "; ")
}
