package filter

import (
	"sync"

	"ad-network/demand/internal/domain"
)

var (
	mu      sync.Mutex
	current domain.CampaignTargetFilter
)

// SetCampaignTargetFilter swaps the live filter. A rebuild stores a new value here.
func SetCampaignTargetFilter(next domain.CampaignTargetFilter) {
	mu.Lock()
	current = next
	mu.Unlock()
}

// CampaignTargetFilter returns the filter the pipelines read.
func CampaignTargetFilter() domain.CampaignTargetFilter {
	mu.Lock()
	targetFilter := current
	mu.Unlock()

	return targetFilter
}
