package targetfilter

import (
	"fmt"
	"strings"

	"ad-network/demand/internal/domain"
)

// ExplainURL объясняет, почему bitID не прошёл URL-таргеты. Вызывается только в тестовом прогоне с трассировкой.
func (filter *CampaignTargetFilter) ExplainURL(bitID uint32, facts domain.URLBidRequestFacts) string {
	if filter == nil || filter.URL == nil {
		return "Индекс таргетов URL не инициализирован"
	}
	return explainShared(&filter.URL.shared, bitID, facts.BidRequestFacts, nil)
}

// ExplainVideo объясняет, почему bitID не прошёл video-таргеты. Вызывается только в тестовом прогоне с трассировкой.
func (filter *CampaignTargetFilter) ExplainVideo(bitID uint32, facts domain.VideoBidRequestFacts) string {
	if filter == nil || filter.Video == nil {
		return "Индекс таргетов Video не инициализирован"
	}
	return explainShared(&filter.Video.shared, bitID, facts.BidRequestFacts, nil)
}

// ExplainDisplay объясняет, почему bitID не прошёл display-таргеты. Вызывается только в тестовом прогоне с трассировкой.
func (filter *CampaignTargetFilter) ExplainDisplay(bitID uint32, facts domain.DisplayBidRequestFacts) string {
	if filter == nil || filter.Display == nil {
		return "Индекс таргетов Display не инициализирован"
	}
	return explainShared(&filter.Display.shared, bitID, facts.BidRequestFacts, nil)
}

// ExplainNative объясняет, почему bitID не прошёл native-таргеты. Вызывается только в тестовом прогоне с трассировкой.
func (filter *CampaignTargetFilter) ExplainNative(bitID uint32, facts domain.NativeBidRequestFacts) string {
	if filter == nil || filter.Native == nil {
		return "Индекс таргетов Native не инициализирован"
	}
	extra := []dimCheck{
		{label: "Context (native)", dim: filter.Native.context, id: facts.Context},
		{label: "Placement type (native)", dim: filter.Native.placementType, id: facts.PlacementType},
	}
	return explainShared(&filter.Native.shared, bitID, facts.BidRequestFacts, extra)
}

type dimCheck struct {
	label     string
	dim       *dimensionBitmaps
	isBool    bool
	id        uint64
	bval      bool
	trueName  string
	falseName string
}

func explainShared(s *sharedTargetBitmaps, bitID uint32, facts domain.BidRequestFacts, extra []dimCheck) string {
	if s == nil || s.campaigns == nil || !s.campaigns.Contains(bitID) {
		return "Кампания не загружена в битмап-индекс этого формата"
	}

	checks := []dimCheck{
		{label: "Страна", dim: s.country, id: facts.Country},
		{label: "ISP", dim: s.isp, id: facts.ISP},
		{label: "Оператор", dim: s.carrier, id: facts.Carrier},
		{label: "Тип сети", dim: s.isMobile, isBool: true, bval: facts.IsMobileNetwork},
		{label: "ОС", dim: s.os, id: facts.OS},
		{label: "Версия ОС", dim: s.osVersion, id: facts.OSVersion},
		{label: "Браузер", dim: s.client, id: facts.Client},
		{label: "Тип устройства", dim: s.deviceType, id: facts.DeviceType},
		{label: "Модель устройства", dim: s.deviceModel, id: facts.DeviceModel},
		{label: "Язык устройства", dim: s.deviceLang, id: facts.DeviceLang},
		{label: "IPv6", dim: s.isIPv6, isBool: true, bval: facts.IsIPv6},
		{label: "In-app / In-web", dim: s.isInApp, isBool: true, bval: facts.IsInApp, trueName: "in-app", falseName: "in-web"},
		{label: "Версия браузера", dim: s.clientVersion, id: facts.ClientVersion},
	}
	checks = append(checks, extra...)

	var reasons []string
	for _, c := range checks {
		if c.dim == nil {
			continue
		}
		if reason := explainDim(c, bitID); reason != "" {
			reasons = append(reasons, reason)
		}
	}

	if len(reasons) == 0 {
		return "Кампания отсеяна битмап-фильтром таргетов"
	}
	return "Не совпали таргеты: " + strings.Join(reasons, "; ")
}

func explainDim(c dimCheck, bitID uint32) string {
	if c.isBool {
		flag := uint64(0)
		valLabel := c.falseName
		if valLabel == "" {
			valLabel = "нет"
		}
		if c.bval {
			flag = 1
			valLabel = c.trueName
			if valLabel == "" {
				valLabel = "да"
			}
		}
		if c.dim.getBool(c.bval).Contains(bitID) {
			return ""
		}
		if ex := c.dim.exclude[flag]; ex != nil && ex.Contains(bitID) {
			return fmt.Sprintf("%s (значение «%s» в исключении)", c.label, valLabel)
		}
		return fmt.Sprintf("%s (в запросе «%s», не входит в выбранные)", c.label, valLabel)
	}

	if c.dim.getID(c.id).Contains(bitID) {
		return ""
	}
	if c.id == 0 {
		return fmt.Sprintf("%s (значение не передано в запросе, а у кампании задано ограничение)", c.label)
	}
	if ex := c.dim.exclude[c.id]; ex != nil && ex.Contains(bitID) {
		return fmt.Sprintf("%s (значение из запроса в исключении)", c.label)
	}
	return fmt.Sprintf("%s (значение из запроса не входит в выбранные)", c.label)
}
