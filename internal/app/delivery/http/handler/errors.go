package handler

import (
	"fmt"
	"net/http"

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

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%w: id must be a uuid", domain.ErrValidation)
	}
	return id, nil
}

func errValidation(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrValidation, msg)
}
