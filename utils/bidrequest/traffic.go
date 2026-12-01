package bidrequest

import (
	"encoding/json"
	"net/netip"
	"strings"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// Traffic — значения запроса, с которыми сравниваются списки кампаний.
type Traffic struct {
	IP       netip.Addr
	HasIP    bool
	SiteID   string
	SpotID   string
	Domain   string
	Bundle   string
	Keywords []string
}

// SourceExt — source.ext.id и source.ext.name.
type SourceExt struct {
	ID   string
	Name string
}

// TrafficOf читает поля списков из первого показа.
func TrafficOf(bidRequest *openrtb2.BidRequest) Traffic {
	traffic := Traffic{}

	if bidRequest == nil {
		return traffic
	}

	if bidRequest.Device != nil {
		rawIP := bidRequest.Device.IP

		if rawIP == "" {
			rawIP = bidRequest.Device.IPv6
		}

		addr, err := netip.ParseAddr(rawIP)

		if err == nil {
			traffic.IP = addr
			traffic.HasIP = true
		}
	}

	if bidRequest.Site != nil && bidRequest.Site.ID != "" {
		traffic.SiteID = bidRequest.Site.ID
	} else if bidRequest.App != nil {
		traffic.SiteID = bidRequest.App.ID
	}

	if len(bidRequest.Imp) > 0 {
		traffic.SpotID = bidRequest.Imp[0].TagID
	}

	if bidRequest.Site != nil && bidRequest.Site.Domain != "" {
		traffic.Domain = bidRequest.Site.Domain
	} else if bidRequest.App != nil {
		traffic.Domain = bidRequest.App.Domain
	}

	if bidRequest.App != nil {
		traffic.Bundle = bidRequest.App.Bundle
	}

	traffic.Keywords = keywordsOf(bidRequest)

	return traffic
}

func keywordsOf(bidRequest *openrtb2.BidRequest) []string {
	if bidRequest == nil {
		return nil
	}

	if IsInApp(bidRequest) && bidRequest.App != nil {
		return keywordTokens(bidRequest.App.Keywords, bidRequest.App.KwArray)
	}

	if bidRequest.Site != nil {
		return keywordTokens(bidRequest.Site.Keywords, bidRequest.Site.KwArray)
	}

	return nil
}

func keywordTokens(csv string, extra []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(extra)+1)
	add := func(raw string) {
		word := strings.ToLower(strings.TrimSpace(raw))
		if word == "" {
			return
		}
		if _, ok := seen[word]; ok {
			return
		}
		seen[word] = struct{}{}
		out = append(out, word)
	}
	for _, part := range strings.Split(csv, ",") {
		add(part)
	}
	for _, part := range extra {
		add(part)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// SourceOf читает source.ext. Нет id — источника нет.
func SourceOf(bidRequest *openrtb2.BidRequest) SourceExt {
	if bidRequest == nil || bidRequest.Source == nil || len(bidRequest.Source.Ext) == 0 {
		return SourceExt{}
	}

	var ext struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	if err := json.Unmarshal(bidRequest.Source.Ext, &ext); err != nil {
		return SourceExt{}
	}

	return SourceExt{ID: ext.ID, Name: ext.Name}
}

// DomainEqual сообщает совпадение хоста без учёта регистра и без раскрытия поддоменов.
func DomainEqual(requestDomain, listedDomain string) bool {
	return strings.EqualFold(requestDomain, listedDomain)
}
