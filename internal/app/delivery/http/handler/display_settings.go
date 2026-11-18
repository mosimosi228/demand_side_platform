package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/displaysettings/command"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateDisplaySettings inserts display creative settings.
func CreateDisplaySettings(w http.ResponseWriter, r *http.Request) {
	var req request.CreateDisplaySettings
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
		Width:       req.Width,
		Height:      req.Height,
		ImageURL:    req.ImageURL,
		MimeType:    req.MimeType,
		AltText:     req.AltText,
		IframeURL:   req.IframeURL,
		RedirectURL: req.RedirectURL,
		Pixels:      req.Pixels,
	})
	answer.SendCreated(w, r, row, err)
}

// DeleteDisplaySettings removes display creative settings.
func DeleteDisplaySettings(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteDisplaySettings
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
