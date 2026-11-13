package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/domain"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

// Error answers unknown routes and methods that are not allowed.
var Error = &ErrorImplementation{}

type ErrorImplementation struct{}

func (h *ErrorImplementation) NotFound(w http.ResponseWriter, r *http.Request) {
	_ = render.Render(w, r, answer.ErrNotFound)
}

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		_ = render.Render(w, r, answer.ErrCode(http.StatusNotFound, "not_found", "not found"))
	case errors.Is(err, domain.ErrConflict):
		_ = render.Render(w, r, answer.ErrCode(http.StatusConflict, "conflict", "already exists"))
	case errors.Is(err, domain.ErrReference):
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "invalid_reference", "related record not found"))
	case errors.Is(err, domain.ErrInUse):
		msg := "record is in use"
		var used *domain.InUseError
		if errors.As(err, &used) && used.Ref != "" {
			msg = used.Ref
		}
		_ = render.Render(w, r, answer.ErrCode(http.StatusConflict, "in_use", msg))
	case errors.Is(err, domain.ErrClient):
		_ = render.Render(w, r, answer.ErrCode(http.StatusUnauthorized, "invalid_client", "invalid client"))
	case errors.Is(err, domain.ErrCredentials):
		_ = render.Render(w, r, answer.ErrCode(http.StatusUnauthorized, "invalid_grant", "invalid credentials"))
	case errors.Is(err, domain.ErrRefresh):
		_ = render.Render(w, r, answer.ErrCode(http.StatusUnauthorized, "invalid_grant", "invalid refresh"))
	case errors.Is(err, domain.ErrNoSigningKey):
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "no_signing_key", "no active signing key"))
	case errors.Is(err, domain.ErrValidation):
		msg := strings.TrimPrefix(err.Error(), domain.ErrValidation.Error()+": ")
		_ = render.Render(w, r, answer.ErrCode(http.StatusBadRequest, "validation", msg))
	default:
		_ = render.Render(w, r, answer.ErrCoded(err, http.StatusInternalServerError, "internal", "internal error"))
	}
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: id must be a uuid", domain.ErrValidation)
	}
	return id, nil
}
