package handler

import (
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/service/media"
)

// MediaConfig отдаёт базу CDN, чтобы консоль собирала ссылку из ключа cdn://.
func MediaConfig(w http.ResponseWriter, r *http.Request) {
	answer.JSON(w, r, map[string]string{"cdn_base": media.PublicBase()})
}
