package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/service/targetdict"
)

// ListTargetLists возвращает справочники таргетов для консоли.
func ListTargetLists(w http.ResponseWriter, r *http.Request) {
	rows, err := targetdict.List(r.Context())

	if err != nil {
		answer.Err(w, r, err)
		return
	}

	answer.JSON(w, r, rows)
}
