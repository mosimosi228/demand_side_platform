package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-network/demand/internal/app/delivery/http/request"

	"github.com/mosimosi228/kit/iam"
)

func TestPostSelfSendsClientHeaders(t *testing.T) {
	var gotID, gotSecret, gotProject, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = r.Header.Get("X-Client-ID")
		gotSecret = r.Header.Get("X-Client-Secret")
		gotProject = r.Header.Get("X-Project-ID")
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	client := &iam.Client{
		Base:         srv.URL,
		ProjectID:    "project",
		ClientID:     "dsp",
		ClientSecret: "secret",
		HTTPClient:   srv.Client(),
	}
	err := postIAM(context.Background(), client, "/api/v1/users/abc/account", map[string]any{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if gotID != "dsp" || gotSecret != "secret" || gotProject != "project" || gotPath != "/api/v1/users/abc/account" {
		t.Fatalf("id %q project %q path %q", gotID, gotProject, gotPath)
	}
}

func TestPostIAMEmailSendOmitsClientSecret(t *testing.T) {
	var gotSecret, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSecret = r.Header.Get("X-Client-Secret")
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	client := &iam.Client{
		Base:         srv.URL,
		ProjectID:    "7ce63120-a3d1-4262-9c38-92504a780b02",
		ClientID:     "dsp",
		ClientSecret: "secret",
		HTTPClient:   srv.Client(),
	}
	err := postIAM(context.Background(), client, "/api/v1/email/confirm/send", map[string]string{
		"email":      "a@b.c",
		"project_id": client.ProjectID,
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if gotSecret != "" || gotPath != "/api/v1/email/confirm/send" || !strings.Contains(gotBody, `"email":"a@b.c"`) || !strings.Contains(gotBody, client.ProjectID) {
		t.Fatalf("secret %q path %q body %s", gotSecret, gotPath, gotBody)
	}
}

func TestMessengerProfileOmitsBlank(t *testing.T) {
	blank := "  "
	telegram := " @ada "
	got := messengerProfile(request.AccountName{Telegram: &telegram, WhatsApp: &blank})
	if got["telegram"] != "@ada" || got["whatsapp"] != nil {
		t.Fatalf("%v", got)
	}
	if _, ok := got["max"]; ok {
		t.Fatal("max")
	}
}

func TestPostSelfMapsIAMError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"code":"not_found","error":"missing","status":"Not Found"}`)
	}))
	defer srv.Close()
	client := &iam.Client{Base: srv.URL, HTTPClient: srv.Client()}
	err := postIAM(context.Background(), client, "/api/v1/email/confirm/send", map[string]any{}, false)
	if !strings.Contains(err.Error(), "not_found") {
		t.Fatal(err)
	}
}
