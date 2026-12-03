package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAuthProvidersOffWithoutRedirect(t *testing.T) {
	SetGoogleRedirect("")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/providers", nil)
	rr := httptest.NewRecorder()
	AuthProviders(rr, req)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"google":false`) {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
}

func TestGoogleStartMissingRedirect(t *testing.T) {
	SetGoogleRedirect("")
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/google", nil)
	rr := httptest.NewRecorder()
	GoogleStart(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
}

func TestGoogleTokenRejectsStaleState(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/google", strings.NewReader(`{"code":"abc","state":"nope"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: googleStateCookie, Value: "other"})
	rr := httptest.NewRecorder()
	GoogleToken(rr, req)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "invalid_grant") {
		t.Fatalf("%d %s", rr.Code, rr.Body.String())
	}
}

func TestStateMatches(t *testing.T) {
	if !stateMatches("abc", "abc") {
		t.Fatal("same")
	}
	if stateMatches("", "") || stateMatches("abc", "ab") || stateMatches("abc", "abd") {
		t.Fatal("mismatch")
	}
}
