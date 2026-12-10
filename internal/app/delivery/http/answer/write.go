package answer

import (
	"errors"
	"net/http"
	"strings"

	"ad-network/demand/internal/domain"
	"github.com/go-chi/render"
)

// Err кладёт ошибку домена в HTTP-ответ.
func Err(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		_ = render.Render(w, r, ErrCode(http.StatusNotFound, "not_found", "not found"))
	case errors.Is(err, domain.ErrConflict):
		_ = render.Render(w, r, ErrCode(http.StatusConflict, "conflict", "already exists"))
	case errors.Is(err, domain.ErrReference):
		_ = render.Render(w, r, ErrCode(http.StatusBadRequest, "invalid_reference", "related record not found"))
	case errors.Is(err, domain.ErrInUse):
		msg := "record is in use"
		var used *domain.InUseError
		if errors.As(err, &used) && used.Ref != "" {
			msg = used.Ref
		}
		_ = render.Render(w, r, ErrCode(http.StatusConflict, "in_use", msg))
	case errors.Is(err, domain.ErrClient):
		_ = render.Render(w, r, ErrCode(http.StatusUnauthorized, "invalid_client", "invalid client"))
	case errors.Is(err, domain.ErrCredentials):
		_ = render.Render(w, r, ErrCode(http.StatusUnauthorized, "invalid_grant", "invalid credentials"))
	case errors.Is(err, domain.ErrRefresh):
		_ = render.Render(w, r, ErrCode(http.StatusUnauthorized, "invalid_grant", "invalid refresh"))
	case errors.Is(err, domain.ErrNoSigningKey):
		_ = render.Render(w, r, ErrCode(http.StatusBadRequest, "no_signing_key", "no active signing key"))
	case errors.Is(err, domain.ErrForbidden):
		msg := strings.TrimPrefix(err.Error(), domain.ErrForbidden.Error()+": ")
		_ = render.Render(w, r, ErrCode(http.StatusForbidden, "forbidden", msg))
	case errors.Is(err, domain.ErrRateLimit):
		_ = render.Render(w, r, ErrRateLimit)
	case errors.Is(err, domain.ErrValidation):
		msg := strings.TrimPrefix(err.Error(), domain.ErrValidation.Error()+": ")
		_ = render.Render(w, r, ErrCode(http.StatusBadRequest, "validation", msg))
	default:
		_ = render.Render(w, r, ErrCoded(err, http.StatusInternalServerError, "internal", "internal error"))
	}
}

// Validation пишет 400 после проверки запроса.
func Validation(w http.ResponseWriter, r *http.Request, err error) {
	_ = render.Render(w, r, ErrCode(http.StatusBadRequest, "validation", err.Error()))
}

// SendCreated пишет новую строку или ответ с ошибкой.
func SendCreated(w http.ResponseWriter, r *http.Request, row any, err error) {
	if err != nil {
		Err(w, r, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, row)
}

// Removed пишет ответ об удалении или ответ с ошибкой.
func Removed(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		Err(w, r, err)
		return
	}
	_ = render.Render(w, r, Deleted)
}

// JSON пишет успешное тело.
func JSON(w http.ResponseWriter, r *http.Request, v any) {
	render.JSON(w, r, v)
}

// Page пишет постраничный список.
func Page[T any](w http.ResponseWriter, r *http.Request, items []T, page, limit int, total int64) {
	render.JSON(w, r, NewLists(items, page, limit, total))
}
