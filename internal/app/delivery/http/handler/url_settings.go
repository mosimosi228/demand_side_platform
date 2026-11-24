package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/urlsettings/command"
	"ad-network/demand/internal/app/service/urlsettings/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateURLSettings вставляет настройки URL-креатива.
func CreateURLSettings(w http.ResponseWriter, r *http.Request) {
	var req request.CreateURLSettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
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
		RedirectURL: req.RedirectURL,
		TabBehavior: mapping.TabBehaviorType(req.TabBehavior),
	})
	answer.SendCreated(w, r, row, err)
}

// GetURLSettings возвращает настройки URL-креатива.
func GetURLSettings(w http.ResponseWriter, r *http.Request) {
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

// UpdateURLSettings заменяет настройки URL-креатива.
func UpdateURLSettings(w http.ResponseWriter, r *http.Request) {
	creativeID, ok := creativePath(w, r)
	if !ok {
		return
	}
	var req request.CreateURLSettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.CreateInput{
		CreativeID:  creativeID,
		RedirectURL: req.RedirectURL,
		TabBehavior: mapping.TabBehaviorType(req.TabBehavior),
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteURLSettings удаляет настройки URL-креатива.
func DeleteURLSettings(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteURLSettings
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
