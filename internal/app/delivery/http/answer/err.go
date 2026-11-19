package answer

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/render"
)

type ErrResponse struct {
	Err            error `json:"-"` // low-level runtime error
	HTTPStatusCode int   `json:"-"` // http response status code

	StatusText string `json:"status"`          // user-level status message
	AppCode    string `json:"code,omitempty"`  // application-specific error code
	ErrorText  string `json:"error,omitempty"` // application-level error message, for debugging
}

func (e *ErrResponse) Render(w http.ResponseWriter, r *http.Request) error {
	switch e.HTTPStatusCode {
	case http.StatusUnauthorized:
		slog.Info("Unauthorized", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusBadGateway:
		slog.Error("Bad gateway", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusInternalServerError:
		slog.Error("Internal server error", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusForbidden:
		slog.Info("Forbidden")
	case http.StatusBadRequest:
		slog.Warn("Bad request", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusConflict:
		slog.Warn("Conflict", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusNotFound:
		slog.Info("Not found", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	case http.StatusTooManyRequests:
		slog.Warn("Top Many Requests", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	default:
		slog.Debug("Unknown error", slog.Any("error", e.Err), slog.Any("status", e.StatusText))
	}

	render.Status(r, e.HTTPStatusCode)
	return nil
}

func ErrBadRequest(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusBadRequest,
		StatusText:     "Bad Request",
		ErrorText:      err.Error(),
	}
}

func ErrForbiddenMsg(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusForbidden,
		StatusText:     "Forbidden",
		ErrorText:      err.Error(),
	}
}

func ErrRender(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusUnprocessableEntity,
		StatusText:     "Error rendering response",
		ErrorText:      err.Error(),
	}
}

func ErrBadGateway(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusBadGateway,
		StatusText:     "Bad Gateway",
		ErrorText:      err.Error(),
	}
}

func ErrInternalError(err error) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: http.StatusInternalServerError,
		StatusText:     "Internal server error!",
		ErrorText:      err.Error(),
	}
}

// ErrCode is an IAM error with a string application code.
// The code stays a string: in_use, invalid_client, invalid_grant, and the rest of the API.
func ErrCode(status int, code, msg string) render.Renderer {
	return ErrCoded(errors.New(msg), status, code, msg)
}

// ErrCoded logs err and writes code plus msg to the client.
func ErrCoded(err error, status int, code, msg string) render.Renderer {
	return &ErrResponse{
		Err:            err,
		HTTPStatusCode: status,
		StatusText:     statusText(status),
		AppCode:        code,
		ErrorText:      msg,
	}
}

func statusText(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Bad Request"
	case http.StatusUnauthorized:
		return "Unauthorized!"
	case http.StatusForbidden:
		return "Forbidden!"
	case http.StatusNotFound:
		return "Resource not found!"
	case http.StatusConflict:
		return "Conflict"
	case http.StatusUnprocessableEntity:
		return "Error rendering response"
	case http.StatusTooManyRequests:
		return "To many requests!"
	case http.StatusBadGateway:
		return "Bad Gateway"
	case http.StatusInternalServerError:
		return "Internal server error!"
	default:
		if text := http.StatusText(status); text != "" {
			return text
		}
		return "error"
	}
}

var NotFoundRowsInResult = &ErrResponse{HTTPStatusCode: http.StatusBadRequest, StatusText: "Not found rows in result!"}
var ErrNotFound = &ErrResponse{HTTPStatusCode: http.StatusNotFound, StatusText: "Resource not found!"}
var ErrUnauthorized = &ErrResponse{HTTPStatusCode: http.StatusUnauthorized, StatusText: "Unauthorized!"}
var ErrForbidden = &ErrResponse{HTTPStatusCode: http.StatusForbidden, StatusText: "Forbidden!"}
var ErrRateLimit = &ErrResponse{HTTPStatusCode: http.StatusTooManyRequests, StatusText: "To many requests!"}
