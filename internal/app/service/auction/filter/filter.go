package filter

import (
	"sync"

	"ad-network/demand/internal/domain"
)

var (
	mu      sync.Mutex
	current domain.CampaignTargetFilter
)

// SetCampaignTargetFilter подменяет живой фильтр. Пересборка кладёт сюда новое значение.
func SetCampaignTargetFilter(next domain.CampaignTargetFilter) {
	mu.Lock()
	current = next
	mu.Unlock()
}

// CampaignTargetFilter возвращает фильтр, который читают пайплайны.
func CampaignTargetFilter() domain.CampaignTargetFilter {
	mu.Lock()
	targetFilter := current
	mu.Unlock()

	return targetFilter
}
