package campaignlist

import (
	"net/netip"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
)

// Allow keeps campaigns whose whitelist types all match. An empty type does not filter.
func Allow(bits []uint32, traffic bidrequest.Traffic, sourceID uuid.UUID) []uint32 {
	kept := make([]uint32, 0, len(bits))

	for _, bitID := range bits {
		lists, ok := listsOf(bitID)

		if !ok || allows(lists.white, traffic, sourceID) {
			kept = append(kept, bitID)
		}
	}

	return kept
}

// Deny drops campaigns that hit any blacklist value. A missing request value is not a hit.
func Deny(bits []uint32, traffic bidrequest.Traffic, sourceID uuid.UUID) []uint32 {
	kept := make([]uint32, 0, len(bits))

	for _, bitID := range bits {
		lists, ok := listsOf(bitID)

		if ok && denies(lists.black, traffic, sourceID) {
			continue
		}

		kept = append(kept, bitID)
	}

	return kept
}

func allows(groups map[domain.ListType][]string, traffic bidrequest.Traffic, sourceID uuid.UUID) bool {
	for listType, values := range groups {
		if len(values) == 0 {
			continue
		}

		if !matchesAny(listType, values, traffic, sourceID) {
			return false
		}
	}

	return true
}

func denies(groups map[domain.ListType][]string, traffic bidrequest.Traffic, sourceID uuid.UUID) bool {
	for listType, values := range groups {
		if len(values) == 0 {
			continue
		}

		if matchesAny(listType, values, traffic, sourceID) {
			return true
		}
	}

	return false
}

func matchesAny(listType domain.ListType, values []string, traffic bidrequest.Traffic, sourceID uuid.UUID) bool {
	for _, value := range values {
		if matches(listType, value, traffic, sourceID) {
			return true
		}
	}

	return false
}

func matches(listType domain.ListType, value string, traffic bidrequest.Traffic, sourceID uuid.UUID) bool {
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
		return sourceID != uuid.Nil && sourceID.String() == value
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
