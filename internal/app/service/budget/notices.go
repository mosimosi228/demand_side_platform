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
	Open      string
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

// BuildNotices собирает абсолютные URL на публичной базе. s всегда advertise этой ноды.
func BuildNotices(publicBase, advertise string, key Key, creativeID uuid.UUID) Notices {
	publicBase = strings.TrimRight(publicBase, "/")
	advertise = strings.TrimRight(advertise, "/")
	if publicBase == "" || !key.Ok() {
		return Notices{}
	}
	q := url.Values{}
	q.Set("id", key.ID)
	if advertise != "" {
		q.Set("s", advertise)
	}
	join := func() string {
		return "?" + q.Encode()
	}
	win := publicBase + "/budget/win" + join()
	loss := publicBase + "/budget/loss" + join()
	show := publicBase + "/budget/show" + join()
	if creativeID != uuid.Nil {
		q.Set("cr", creativeID.String())
	}
	click := publicBase + "/budget/click" + join()
	open := publicBase + "/budget/open" + join()
	q.Set("ping", "1")
	clickPing := publicBase + "/budget/click" + join()
	return Notices{Win: win, Loss: loss, Show: show, Click: click, ClickPing: clickPing, Open: open}
}

func (b *Book) Notices(req *openrtb2.BidRequest, key Key, creativeID uuid.UUID) Notices {
	if b == nil {
		return Notices{}
	}
	return BuildNotices(PublicBase(b.settings.PublicHost, req), b.settings.Advertise, key, creativeID)
}

// Mine — событие для этого процесса: пустой s или наш advertise.
func (b *Book) Mine(s string) bool {
	if b == nil {
		return true
	}
	if s == "" || b.settings.Advertise == "" {
		return true
	}
	return strings.TrimRight(s, "/") == strings.TrimRight(b.settings.Advertise, "/")
}

// ForwardURL — один внутренний вызов владельцу. hop=1, чтобы не прыгать дальше.
func ForwardURL(advertise, path, rawQuery string) (string, bool) {
	advertise = strings.TrimRight(advertise, "/")
	if advertise == "" {
		return "", false
	}
	u, err := url.Parse(advertise)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", false
	}
	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", false
	}
	if q.Get("hop") == "1" {
		return "", false
	}
	q.Set("hop", "1")
	u.Path = path
	u.RawQuery = q.Encode()
	u.Fragment = ""
	return u.String(), true
}
