package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/service/source"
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
