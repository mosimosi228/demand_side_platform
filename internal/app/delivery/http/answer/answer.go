package answer

import (
	"net/http"

	"github.com/go-chi/render"
)

type ResponseAnswer struct {
	HTTPStatusCode int    `json:"-"`              // http response status code
	StatusText     string `json:"status"`         // user-level status message
	AppCode        int64  `json:"code,omitempty"` // application-specific error code
}

func (e *ResponseAnswer) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.HTTPStatusCode)
	return nil
}

var OK = &ResponseAnswer{HTTPStatusCode: http.StatusOK, StatusText: "ok!"}
var Created = &ResponseAnswer{HTTPStatusCode: http.StatusCreated, StatusText: "created!"}
var Deleted = &ResponseAnswer{HTTPStatusCode: http.StatusAccepted, StatusText: "deleted!"}
var Ping = &ResponseAnswer{HTTPStatusCode: http.StatusOK, StatusText: "PONG"}

// Lists is a paginated collection.
type Lists[T any] struct {
	Lists []T   `json:"lists"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// NewLists builds a page, using an empty slice when items is nil.
func NewLists[T any](items []T, page, limit int, total int64) Lists[T] {
	if items == nil {
		items = []T{}
	}
	return Lists[T]{Lists: items, Page: page, Limit: limit, Total: total}
}
