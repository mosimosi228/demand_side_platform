package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/modules/finance/internal/config"
	"ad-network/demand/modules/finance/internal/outbox"
	"ad-network/demand/modules/finance/internal/provider"
	"ad-network/demand/modules/finance/internal/store"
	"ad-network/demand/modules/finance/internal/wallet"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/iam"
)

type countingProvider struct {
	name  string
	calls int
}

func (c *countingProvider) Name() string { return c.name }

func TestHTTPBalanceHistoryAndMoves(t *testing.T) {
	prev := allow
	t.Cleanup(func() {
		allow = prev
		Clear()
	})
	allow = func(ctx context.Context, name string) (bool, error) {
		if name != permFull {
			return false, nil
		}
		user, ok := mws.UserFromContext(ctx)
		return ok && user.Role == "finance", nil
	}
	box, err := outbox.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = box.Close() })
	w := wallet.New(config.Defaults("node"), store.NewMemory(), box, 5*time.Second, 30*time.Minute)
	w.SetNow(func() time.Time { return time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC) })
	Use(w)
	reg := provider.New()
	reg.Register(&countingProvider{name: "capitalist"})

	self := uuid.New()
	other := uuid.New()
	r := chi.NewRouter()
	Mount(r)

	rec := httptest.NewRecorder()
	req := asUser(httptest.NewRequest(http.MethodGet, "/finance/balance", nil), self.String(), "user")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"free":"0.000000"`) {
		t.Fatalf("self %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodGet, "/finance/users/"+other.String()+"/balance", nil), self.String(), "user")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("foreign %d %s", rec.Code, rec.Body.String())
	}

	body := `{"amount":"1.500","idempotency_key":"top-1","comment":"seed"}`
	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodPost, "/finance/users/"+other.String()+"/credit", strings.NewReader(body)), self.String(), "finance")
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"free":"1.500000"`) {
		t.Fatalf("credit %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodPost, "/finance/users/"+other.String()+"/credit", strings.NewReader(body)), self.String(), "finance")
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"balance":"1.500000"`) {
		t.Fatalf("repeat %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodPost, "/finance/users/"+other.String()+"/debit", strings.NewReader(`{"amount":"2","idempotency_key":"out"}`)), self.String(), "finance")
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("overdraft %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodPost, "/finance/users/"+other.String()+"/debit", strings.NewReader(`{"amount":"0.500","idempotency_key":"out-1"}`)), self.String(), "finance")
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"free":"1.000000"`) {
		t.Fatalf("debit %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodGet, "/finance/users/"+other.String()+"/transactions", nil), self.String(), "finance")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kind":"credit"`) || !strings.Contains(rec.Body.String(), `"kind":"debit"`) {
		t.Fatalf("history %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	req = asUser(httptest.NewRequest(http.MethodGet, "/finance/transactions", nil), other.String(), "user")
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total":2`) {
		t.Fatalf("own history %d %s", rec.Code, rec.Body.String())
	}
	if _, ok := reg.Get("capitalist"); !ok {
		t.Fatal("provider registry")
	}
}

func asUser(r *http.Request, id, role string) *http.Request {
	user := &mws.User{User: iam.User{ID: id}, Role: role}
	return r.WithContext(context.WithValue(r.Context(), mws.UserCtxParam, user))
}
