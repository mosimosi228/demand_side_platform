package handler

import (
	"fmt"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/domain"

	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

// Error отвечает на неизвестные маршруты и методы, которые не разрешены.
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

func creativePath(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	var req request.DeleteURLSettings
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return uuid.UUID{}, false
	}
	id, err := parseUUID(req.CreativeID)
	if err != nil {
		answer.Err(w, r, err)
		return uuid.UUID{}, false
	}
	return id, true
}

func errValidation(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrValidation, msg)
}

func errForbidden(msg string) error {
	return fmt.Errorf("%w: %s", domain.ErrForbidden, msg)
}
