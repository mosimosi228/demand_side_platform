package http

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestAskPathRegistered(t *testing.T) {
	h := testRouter()
	id := "11111111-1111-4111-8111-111111111111"
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/display/ask/"+id, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound || !strings.Contains(rr.Body.String(), `"code":"not_found"`) {
		t.Fatalf("ask %d %s", rr.Code, rr.Body.String())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/banner/ask/"+id, strings.NewReader(`{}`)))
	if rr.Code != http.StatusNotFound || strings.Contains(rr.Body.String(), `"code":"not_found"`) {
		t.Fatalf("banner %d %s", rr.Code, rr.Body.String())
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
