package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/nativesettings/command"
	"ad-network/demand/internal/app/service/nativesettings/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateNativeSettings вставляет настройки native-креатива.
func CreateNativeSettings(w http.ResponseWriter, r *http.Request) {
	var req request.CreateNativeSettings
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
		CreativeID:    creativeID,
		NativeVersion: req.NativeVersion,
		LinkURL:       req.LinkURL,
		Clicktrackers: req.Clicktrackers,
	})
	answer.SendCreated(w, r, row, err)
}

// GetNativeSettings возвращает настройки native-креатива.
func GetNativeSettings(w http.ResponseWriter, r *http.Request) {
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

// UpdateNativeSettings заменяет настройки native-креатива.
func UpdateNativeSettings(w http.ResponseWriter, r *http.Request) {
	creativeID, ok := creativePath(w, r)
	if !ok {
		return
	}
	var req request.CreateNativeSettings
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.CreateInput{
		CreativeID:    creativeID,
		NativeVersion: req.NativeVersion,
		LinkURL:       req.LinkURL,
		Clicktrackers: req.Clicktrackers,
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteNativeSettings удаляет настройки native-креатива.
func DeleteNativeSettings(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteNativeSettings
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
