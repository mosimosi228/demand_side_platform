package budget

import (
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

// Notices — адреса, которые DSP кладёт в ставку.
type Notices struct {
	Win   string
	Loss  string
	Show  string
	Click string
}

// KeyOf читает id запроса и imp.id. Пустой id ставки не отдаём.
func KeyOf(req *openrtb2.BidRequest) (Key, bool) {
	if req == nil || req.ID == "" || len(req.Imp) == 0 || req.Imp[0].ID == "" {
		return Key{}, false
	}
	return Key{RequestID: req.ID, ImpID: req.Imp[0].ID}, true
}

// BuildNotices собирает абсолютные URL, если задан advertise, иначе пути на этом процессе.
func BuildNotices(advertise string, key Key, creativeID uuid.UUID) Notices {
	q := url.Values{}
	q.Set("id", key.RequestID)
	q.Set("imp", key.ImpID)
	if advertise != "" {
		q.Set("s", advertise)
	}
	loss := "/budget/loss?" + q.Encode()
	win := "/budget/win?" + q.Encode()
	show := "/budget/show?" + q.Encode()
	q.Set("cr", creativeID.String())
	click := "/budget/click?" + q.Encode()
	base := strings.TrimRight(advertise, "/")
	if base == "" {
		return Notices{Win: win, Loss: loss, Show: show, Click: click}
	}
	return Notices{
		Win:   base + win,
		Loss:  base + loss,
		Show:  base + show,
		Click: base + click,
	}
}

func (b *Book) Notices(key Key, creativeID uuid.UUID) Notices {
	if b == nil {
		return Notices{}
	}
	return BuildNotices(b.settings.Advertise, key, creativeID)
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
