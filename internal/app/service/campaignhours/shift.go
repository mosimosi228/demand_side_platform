package campaignhours

import (
	"strings"
	"time"

	"ad-network/demand/internal/domain"
)

// DefaultMask — новая кампания крутится все 168 часов.
func DefaultMask() string {
	return domain.AllHours().String()
}

// ShiftMask переносит одну маску между поясами.
func ShiftMask(mask, from, to string, at time.Time) (string, error) {
	h, err := domain.ParseHours(strings.TrimSpace(mask))
	if err != nil {
		return "", err
	}
	next, err := domain.ShiftBetween(h, from, to, at)
	if err != nil {
		return "", err
	}
	return next.String(), nil
}

// ShiftAll переносит каждую маску. Чужие маски в срез не входят и не меняются.
func ShiftAll(masks []string, from, to string, at time.Time) ([]string, error) {
	if from == to {
		out := append([]string(nil), masks...)
		return out, nil
	}
	out := make([]string, len(masks))
	for i, mask := range masks {
		next, err := ShiftMask(mask, from, to, at)
		if err != nil {
			return nil, err
		}
		out[i] = next
	}
	return out, nil
}
