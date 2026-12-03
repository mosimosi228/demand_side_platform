package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-network/demand/internal/app/delivery/http/mws"

	"github.com/mosimosi228/kit/iam"
)

func TestCreateCampaignRequiresVerifiedEmail(t *testing.T) {
	body := `{"format":"display","status":"moderated","payment_model":"per_show","creative_rotation_type":"weight","cpm":1}`
	unverified := campaignRequest(t, body, false)
	rr := httptest.NewRecorder()
	CreateCampaign(rr, unverified)
	if rr.Code != http.StatusForbidden || !strings.Contains(rr.Body.String(), "email_unverified") {
		t.Fatalf("unverified %d %s", rr.Code, rr.Body.String())
	}

	verified := campaignRequest(t, body, true)
	rr = httptest.NewRecorder()
	CreateCampaign(rr, verified)
	if rr.Code == http.StatusForbidden || strings.Contains(rr.Body.String(), "email_unverified") {
		t.Fatalf("verified %d %s", rr.Code, rr.Body.String())
	}
}

func campaignRequest(t *testing.T, body string, verified bool) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/campaigns", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	user := &mws.User{
		User: iam.User{ID: "11111111-1111-1111-1111-111111111111", EmailVerified: verified},
		Role: "user",
	}
	return req.WithContext(context.WithValue(req.Context(), mws.UserCtxParam, user))
}
