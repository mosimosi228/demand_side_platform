package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/source"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/mosimosi228/kit/http_processor"
)

// ListSources returns the source dictionary.
func ListSources(w http.ResponseWriter, r *http.Request) {
	rows, err := source.List(r.Context())
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, rows)
}

// CreateSource inserts a new source into the dictionary.
func CreateSource(w http.ResponseWriter, r *http.Request) {
	var req request.CreateSource
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	row, err := source.Create(r.Context(), req.SourceID, req.Name, mapping.StatusType(req.Status))
	answer.SendCreated(w, r, row, err)
}

// UpdateSource edits or moderates an existing source.
func UpdateSource(w http.ResponseWriter, r *http.Request) {
	var path request.SourceID
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.UpdateSource
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := source.Update(r.Context(), id, req.SourceID, req.Name, mapping.StatusType(req.Status))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteSource removes a source from the dictionary.
func DeleteSource(w http.ResponseWriter, r *http.Request) {
	var path request.SourceID
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, source.Delete(r.Context(), id))
}
