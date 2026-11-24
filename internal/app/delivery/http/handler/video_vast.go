package handler

import (
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/vastfetch"

	"github.com/mosimosi228/kit/http_processor"
)

type vastInspectView struct {
	URL       string   `json:"url"`
	MimeTypes []string `json:"mime_types"`
	Duration  *int32   `json:"duration,omitempty"`
	Width     *int32   `json:"width,omitempty"`
	Height    *int32   `json:"height,omitempty"`
	IsVPAID   bool     `json:"is_vpaid"`
}

// InspectVideoVast качает VAST link и возвращает MIME, размер, длительность и маркер VPAID.
func InspectVideoVast(w http.ResponseWriter, r *http.Request) {
	var req request.InspectVideoVast
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	link := strings.TrimSpace(req.URL)
	info, err := vastfetch.Load(r.Context(), link)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	view := vastInspectView{URL: link, MimeTypes: info.Mimes, IsVPAID: info.VPAID}
	if info.Duration > 0 {
		d := info.Duration
		view.Duration = &d
	}
	if info.Width > 0 {
		n := info.Width
		view.Width = &n
	}
	if info.Height > 0 {
		n := info.Height
		view.Height = &n
	}
	answer.JSON(w, r, view)
}
