package mws

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSAllowsOnlyWebOrigin(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := CORS(nil)(next)

	for _, origin := range []string{"http://127.0.0.1:5173", "http://localhost:5173"} {
		allowed := httptest.NewRequest(http.MethodOptions, "/api/v1/projects", nil)
		allowed.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, allowed)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("preflight status %d", rec.Code)
		}
		if rec.Header().Get("Access-Control-Allow-Origin") != origin {
			t.Fatalf("origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "DELETE") {
			t.Fatalf("methods %q", rec.Header().Get("Access-Control-Allow-Methods"))
		}
		if rec.Header().Get("Access-Control-Allow-Credentials") != "true" {
			t.Fatalf("credentials %q", rec.Header().Get("Access-Control-Allow-Credentials"))
		}
		if !strings.Contains(rec.Header().Get("Access-Control-Allow-Headers"), "Authorization") {
			t.Fatalf("headers %q", rec.Header().Get("Access-Control-Allow-Headers"))
		}
	}

	other := httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil)
	other.Header.Set("Origin", "http://evil.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, other)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("pass-through status %d", rec.Code)
	}
}

func TestCORSAllowsNamedPageWithoutCookie(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := CORS([]string{"http://shop.example"})(next)

	page := httptest.NewRequest(http.MethodOptions, "/api/v1/users", nil)
	page.Header.Set("Origin", "http://shop.example")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, page)
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://shop.example" {
		t.Fatalf("origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if rec.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("credentials %q", rec.Header().Get("Access-Control-Allow-Credentials"))
	}

	star := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	star.Header.Set("Origin", "*")
	rec = httptest.NewRecorder()
	CORS([]string{"*"})(next).ServeHTTP(rec, star)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("star origin %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
