package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/videosettings/command"
	"ad-network/demand/internal/app/service/videosettings/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateVideoSettings вставляет настройки video-креатива.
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
		Placement:   req.Placement,
		Linearity:   req.Linearity,
		StartDelay:  req.StartDelay,
		PodSeq:      req.PodSeq,
	})
	answer.SendCreated(w, r, row, err)
}

// GetVideoSettings возвращает настройки video-креатива.
func GetVideoSettings(w http.ResponseWriter, r *http.Request) {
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

// UpdateVideoSettings заменяет настройки video-креатива.
func UpdateVideoSettings(w http.ResponseWriter, r *http.Request) {
	creativeID, ok := creativePath(w, r)
	if !ok {
		return
	}
	var req request.CreateVideoSettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	req.CreativeID = creativeID.String()
	if err := req.Validate(); err != nil {
		answer.Validation(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.CreateInput{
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
		Placement:   req.Placement,
		Linearity:   req.Linearity,
		StartDelay:  req.StartDelay,
		PodSeq:      req.PodSeq,
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteVideoSettings удаляет настройки video-креатива.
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
