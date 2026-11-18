package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/nativeeventtracker/command"
	"ad-network/demand/internal/app/service/nativeeventtracker/query"

	"github.com/mosimosi228/kit/http_processor"
)

// CreateNativeEventtracker inserts a tracker.
func CreateNativeEventtracker(w http.ResponseWriter, r *http.Request) {
	var req request.CreateNativeEventtracker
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
		CreativeID: creativeID,
		Event:      req.Event,
		Method:     req.Method,
		URL:        req.URL,
	})
	answer.SendCreated(w, r, row, err)
}

// ListNativeEventtrackers returns trackers of a creative.
func ListNativeEventtrackers(w http.ResponseWriter, r *http.Request) {
	var req request.ListNativeEventtrackers
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	creativeID, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	rows, err := query.List(r.Context(), creativeID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// DeleteNativeEventtracker removes a tracker.
func DeleteNativeEventtracker(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteNativeEventtracker
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), id))
}
