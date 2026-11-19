package mws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mosimosi228/kit/iam"
)

func TestRequireAuthRejectsMissingToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/campaigns", nil)
	rec := httptest.NewRecorder()
	RequireAuth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler must not run")
	})).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRequireRole(t *testing.T) {
	ok := httptest.NewRequest(http.MethodGet, "/", nil)
	ok = ok.WithContext(context.WithValue(ok.Context(), UserCtxParam, &User{Role: "admin"}))
	rec := httptest.NewRecorder()
	called := false
	RequireRole("admin", "rtb")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		called = true
	})).ServeHTTP(rec, ok)
	if !called || rec.Code != http.StatusOK {
		t.Fatalf("admin: called %v status %d", called, rec.Code)
	}

	denied := httptest.NewRequest(http.MethodGet, "/", nil)
	denied = denied.WithContext(context.WithValue(denied.Context(), UserCtxParam, &User{Role: "user"}))
	rec = httptest.NewRecorder()
	RequireRole("admin")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler must not run")
	})).ServeHTTP(rec, denied)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestRequirePermissionWithoutUser(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	RequirePermission("campaign.write")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("handler must not run")
	})).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestUserFromContext(t *testing.T) {
	user := &User{User: iam.User{ID: "u1"}, Role: "admin"}
	ctx := context.WithValue(context.Background(), UserCtxParam, user)
	got, ok := UserFromContext(ctx)
	if !ok || got.ID != "u1" || got.Role != "admin" {
		t.Fatalf("got %+v ok %v", got, ok)
	}
	if _, ok := UserFromContext(context.Background()); ok {
		t.Fatal("empty context")
	}
}
