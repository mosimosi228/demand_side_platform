package answer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-network/demand/internal/domain"
	"github.com/go-chi/render"
)

func TestDeletedShape(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	if err := render.Render(rec, req, Deleted); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusAccepted {
		t.Fatalf("status %d", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != `{"status":"deleted!"}` {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestErrCodeKeepsStringCode(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	if err := render.Render(rec, req, ErrCode(http.StatusConflict, "in_use", "organizations")); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Status string `json:"status"`
		Error  string `json:"error"`
		Code   string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "Conflict" || body.Code != "in_use" || body.Error != "organizations" {
		t.Fatalf("%+v", body)
	}
}

func TestErrNamesBlockingTable(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/", nil)
	Err(rec, req, &domain.InUseError{Ref: "organizations"})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status %d", rec.Code)
	}
	var body struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Code != "in_use" || body.Error != "organizations" {
		t.Fatalf("%+v", body)
	}
}

func TestNewListsNilIsEmpty(t *testing.T) {
	page := NewLists[int](nil, 1, 100, 0)
	if page.Lists == nil || len(page.Lists) != 0 || page.Page != 1 || page.Limit != 100 || page.Total != 0 {
		t.Fatalf("%+v", page)
	}
}
