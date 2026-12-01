package budget

import (
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Notices — адреса, которые DSP кладёт в ставку.
type Notices struct {
	Win       string
	Loss      string
	Show      string
	Click     string
	ClickPing string
	Direct    string
}

// PublicBase — origin абсолютных ссылок бида. Хост из конфига, схема из imp.secure.
func PublicBase(host string, req *openrtb2.BidRequest) string {
	if host == "" {
		return ""
	}
	scheme := "https"
	if req != nil && len(req.Imp) > 0 && req.Imp[0].Secure != nil && *req.Imp[0].Secure != 1 {
		scheme = "http"
	}
	return scheme + "://" + host
}

// AbsMedia переписывает путь /media на публичную базу бида. Чужой URL не трогает.
func AbsMedia(base, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || base == "" {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.Path == "" && strings.HasPrefix(raw, "/media") {
		u, err = url.Parse(raw)
		if err != nil {
			return raw
		}
	}
	if u.Path != "/media" && !strings.HasPrefix(u.Path, "/media/") {
		return raw
	}
	b, err := url.Parse(base)
	if err != nil || b.Host == "" {
		return raw
	}
	u.Scheme = b.Scheme
	u.Host = b.Host
	u.User = nil
	u.Fragment = ""
	return u.String()
}

// BuildNotices собирает абсолютные URL на публичной базе. Query только id.
func BuildNotices(publicBase string, key Key) Notices {
	publicBase = strings.TrimRight(publicBase, "/")
	if publicBase == "" || !key.Ok() {
		return Notices{}
	}
	q := url.Values{}
	q.Set("id", key.ID)
	join := "?" + q.Encode()
	win := publicBase + "/bid/win" + join
	loss := publicBase + "/bid/loss" + join
	show := publicBase + "/bid/show" + join
	click := publicBase + "/bid/click" + join
	direct := publicBase + "/bid/direct" + join
	q.Set("ping", "1")
	clickPing := publicBase + "/bid/click?" + q.Encode()
	return Notices{Win: win, Loss: loss, Show: show, Click: click, ClickPing: clickPing, Direct: direct}
}

func (b *Book) Notices(req *openrtb2.BidRequest, key Key, _ uuid.UUID) Notices {
	if b == nil {
		return Notices{}
	}
	return BuildNotices(PublicBase(b.settings.PublicHost, req), key)
}

// Advertise — внутренний origin этой ноды.
func (b *Book) Advertise() string {
	if b == nil {
		return ""
	}
	return strings.TrimRight(b.settings.Advertise, "/")
}

// Mine — advertise этой ноды.
func (b *Book) Mine(s string) bool {
	if b == nil {
		return false
	}
	self := b.Advertise()
	if s == "" || self == "" {
		return false
	}
	return strings.TrimRight(s, "/") == self
}
