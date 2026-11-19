package handler

import (
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/command"
	"ad-network/demand/internal/app/service/auction/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateAuction inserts an auction.
func CreateAuction(w http.ResponseWriter, r *http.Request) {
	var req request.CreateAuction
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	cats, err := categories(req.Categories)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		Title:        textOf(req.Title),
		Format:       mapping.FormatType(req.Format),
		Type:         mapping.AuctionType(req.Type),
		Status:       mapping.StatusType(req.Status),
		FloorPrice:   req.FloorPrice,
		IsFixedPrice: req.IsFixedPrice,
		PaymentModel: mapping.PaymentModelType(req.PaymentModel),
		RateWindow:   req.RateWindow,
		RateLimit:    req.RateLimit,
		Categories:   cats,
	})
	answer.SendCreated(w, r, row, err)
}

// ListAuctions returns a page of auctions.
func ListAuctions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	rows, total, err := query.List(r.Context(), mws.Limit(r.Context()), mws.Offset(r.Context()), query.Filter{
		Title:    strings.TrimSpace(q.Get("title")),
		Status:   strings.TrimSpace(q.Get("status")),
		Format:   strings.TrimSpace(q.Get("format")),
		DealType: strings.TrimSpace(q.Get("type")),
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Page(w, r, rows, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// GetAuction returns one auction.
func GetAuction(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteAuction
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := query.Get(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// UpdateAuction replaces an auction.
func UpdateAuction(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteAuction
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.CreateAuction
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	cats, err := categories(req.Categories)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{
		ID: id,
		CreateInput: command.CreateInput{
			Title:        textOf(req.Title),
			Format:       mapping.FormatType(req.Format),
			Type:         mapping.AuctionType(req.Type),
			Status:       mapping.StatusType(req.Status),
			FloorPrice:   req.FloorPrice,
			IsFixedPrice: req.IsFixedPrice,
			PaymentModel: mapping.PaymentModelType(req.PaymentModel),
			RateWindow:   req.RateWindow,
			RateLimit:    req.RateLimit,
			Categories:   cats,
		},
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteAuction removes an auction.
func DeleteAuction(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteAuction
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), id))
}

func textOf(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func categories(raw []string) ([]mapping.IabCategoryType, error) {
	if len(raw) == 0 {
		return []mapping.IabCategoryType{mapping.IabCategoryTypeIAB253}, nil
	}
	out := make([]mapping.IabCategoryType, len(raw))
	for i, item := range raw {
		v := mapping.IabCategoryType(item)
		if !v.Valid() {
			return nil, errValidation("categories")
		}
		out[i] = v
	}
	return out, nil
}
