package campaignlist

import (
	"net/netip"
	"strings"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
)

// Allow оставляет кампании, у которых совпали все типы вайтлиста. Пустой тип не фильтрует.
func Allow(bits []uint32, traffic bidrequest.Traffic, src domain.Source) []uint32 {
	kept := make([]uint32, 0, len(bits))

	for _, bitID := range bits {
		lists, ok := listsOf(bitID)

		if !ok || allows(lists.white, traffic, src) {
			kept = append(kept, bitID)
		}
	}

	return kept
}

// Deny снимает кампании, которые попали в любое значение блеклиста. Нет значения в запросе — это не попадание.
func Deny(bits []uint32, traffic bidrequest.Traffic, src domain.Source) []uint32 {
	kept := make([]uint32, 0, len(bits))

	for _, bitID := range bits {
		lists, ok := listsOf(bitID)

		if ok && denies(lists.black, traffic, src) {
			continue
		}

		kept = append(kept, bitID)
	}

	return kept
}

func allows(groups map[domain.ListType][]string, traffic bidrequest.Traffic, src domain.Source) bool {
	for listType, values := range groups {
		if len(values) == 0 {
			continue
		}
		if skipBundleOnWeb(listType, traffic) {
			continue
		}

		if !matchesAny(listType, values, traffic, src, true) {
			return false
		}
	}

	return true
}

func denies(groups map[domain.ListType][]string, traffic bidrequest.Traffic, src domain.Source) bool {
	for listType, values := range groups {
		if len(values) == 0 {
			continue
		}
		if skipBundleOnWeb(listType, traffic) {
			continue
		}

		if matchesAny(listType, values, traffic, src, false) {
			return true
		}
	}

	return false
}

func skipBundleOnWeb(listType domain.ListType, traffic bidrequest.Traffic) bool {
	return listType == domain.ListBundle && traffic.Bundle == ""
}

func matchesAny(listType domain.ListType, values []string, traffic bidrequest.Traffic, src domain.Source, requireActiveSource bool) bool {
	for _, value := range values {
		if matches(listType, value, traffic, src, requireActiveSource) {
			return true
		}
	}

	return false
}

func matches(listType domain.ListType, value string, traffic bidrequest.Traffic, src domain.Source, requireActiveSource bool) bool {
	switch listType {
	case domain.ListIP:
		return ipMatches(value, traffic)
	case domain.ListSite:
		return traffic.SiteID != "" && traffic.SiteID == value
	case domain.ListSpot:
		return traffic.SpotID != "" && traffic.SpotID == value
	case domain.ListDomain:
		return traffic.Domain != "" && bidrequest.DomainEqual(traffic.Domain, value)
	case domain.ListSource:
		if src.ID == uuid.Nil {
			return false
		}
		if requireActiveSource && src.Status != domain.StatusActive {
			return false
		}
		return src.ID.String() == value
	case domain.ListBundle:
		return traffic.Bundle != "" && traffic.Bundle == value
	case domain.ListKeyword:
		word := strings.ToLower(strings.TrimSpace(value))
		if word == "" {
			return false
		}
		for _, have := range traffic.Keywords {
			if have == word {
				return true
			}
		}
		return false
	default:
		return false
	}
}

func ipMatches(value string, traffic bidrequest.Traffic) bool {
	if !traffic.HasIP {
		return false
	}

	prefix, err := netip.ParsePrefix(value)

	if err != nil || !prefix.IsValid() {
		return false
	}

	prefix = prefix.Masked()

	if traffic.IP.Is4() != prefix.Addr().Is4() {
		return false
	}

	return prefix.Contains(traffic.IP)
}
