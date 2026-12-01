package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/service/remoteimage"
)

// RemoteImage отдаёт чужую картинку с нашего origin, чтобы консоль не упиралась в ORB.
// Файл в хранилище креатива не пишется.
func RemoteImage(w http.ResponseWriter, r *http.Request) {
	body, contentType, err := remoteimage.Fetch(r.Context(), r.URL.Query().Get("url"))
	if err != nil {
		answer.Validation(w, r, err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
