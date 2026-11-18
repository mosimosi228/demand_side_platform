package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/videosettings/command"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateVideoSettings inserts video creative settings.
func CreateVideoSettings(w http.ResponseWriter, r *http.Request) {
	var req request.CreateVideoSettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	creativeID, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		CreativeID:  creativeID,
		VastURL:     req.VastURL,
		MimeTypes:   req.MimeTypes,
		Duration:    int4Of(req.Duration),
		Width:       int4Of(req.Width),
		Height:      int4Of(req.Height),
		SkipAfter:   req.SkipAfter,
		RedirectURL: req.RedirectURL,
		IsVPAID:     req.IsVPAID,
		Pixels:      req.Pixels,
	})
	answer.SendCreated(w, r, row, err)
}

// DeleteVideoSettings removes video creative settings.
func DeleteVideoSettings(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteVideoSettings
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	creativeID, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), creativeID))
}
