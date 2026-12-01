package http

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testRouter() http.Handler {
	return NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
}

func TestRouterPublicBidPaths(t *testing.T) {
	h := testRouter()
	for _, path := range []string{
		"/bid/win?id=x",
		"/bid/loss?id=x",
		"/bid/show?id=x",
		"/bid/click?id=x",
		"/bid/direct?id=x",
	} {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, path, nil))
		if rr.Code == http.StatusNotFound || rr.Code == http.StatusUnauthorized {
			t.Fatalf("%s %d", path, rr.Code)
		}
	}
}

func TestBudgetPathsGone(t *testing.T) {
	h := testRouter()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/budget/win?id=x", nil))
	if rr.Code != http.StatusNotFound {
		t.Fatalf("code %d", rr.Code)
	}
}
