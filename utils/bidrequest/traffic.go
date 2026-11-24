package bidrequest

import (
	"encoding/json"
	"net/netip"
	"strings"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// Traffic — значения запроса, с которыми сравниваются списки кампаний.
type Traffic struct {
	IP     netip.Addr
	HasIP  bool
	SiteID string
	SpotID string
	Domain string
	Bundle string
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

	return traffic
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
