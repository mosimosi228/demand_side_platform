package handler

import (
	"errors"
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/displaysettings/command"
	"ad-network/demand/internal/app/service/displaysettings/query"
	"ad-network/demand/internal/domain"

	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateDisplaySettings вставляет настройки display-креатива.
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
	row, err := command.Create(r.Context(), displayInput(creativeID, req))
	answer.SendCreated(w, r, row, err)
}

// GetDisplaySettings возвращает настройки display-креатива.
func GetDisplaySettings(w http.ResponseWriter, r *http.Request) {
	creativeID, ok := creativePath(w, r)
	if !ok {
		return
	}
	row, err := query.Get(r.Context(), creativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// UpdateDisplaySettings заменяет настройки display-креатива.
func UpdateDisplaySettings(w http.ResponseWriter, r *http.Request) {
	creativeID, ok := creativePath(w, r)
	if !ok {
		return
	}
	var req request.CreateDisplaySettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	req.CreativeID = creativeID.String()
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	existing, err := query.Get(r.Context(), creativeID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		answer.Err(w, r, err)
		return
	}
	if err == nil {
		wasIframe := existing.IframeUrl != nil && strings.TrimSpace(*existing.IframeUrl) != ""
		if err := req.RejectKindChange(wasIframe); err != nil {
			answer.Validation(w, r, err)
			return
		}
	}
	row, err := command.Update(r.Context(), displayInput(creativeID, req))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

func displayInput(creativeID uuid.UUID, req request.CreateDisplaySettings) command.CreateInput {
	xhtml := ""
	if req.XHTML != nil {
		xhtml = *req.XHTML
	}
	return command.CreateInput{
		CreativeID:  creativeID,
		Width:       req.Width,
		Height:      req.Height,
		ImageURL:    req.ImageURL,
		MimeType:    req.MimeType,
		AltText:     req.AltText,
		IframeURL:   req.IframeURL,
		RedirectURL: req.RedirectURL,
		XHTML:       xhtml,
		Pixels:      req.Pixels,
	}
}

// DeleteDisplaySettings удаляет настройки display-креатива.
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
