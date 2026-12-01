package handler

import (
	"net/http"
	"strings"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/access"
	"ad-network/demand/internal/app/service/auction/command"
	"ad-network/demand/internal/app/service/auction/query"
	campaignquery "ad-network/demand/internal/app/service/campaign/query"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateAuction вставляет аукцион.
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
	ext, err := externalIDFor(r, req.ExternalID, nil)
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
		IsPrivate:    req.IsPrivate,
		ExternalID:   ext,
	})
	answer.SendCreated(w, r, viewAuction(r, row), err)
}

// ListAuctions возвращает страницу аукционов.
func ListAuctions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if raw := strings.TrimSpace(q.Get("attach_campaign_id")); raw != "" {
		campaign, ok := readableCampaign(w, r, raw)
		if !ok {
			return
		}
		rows, total, err := query.ListAttachable(r.Context(), mws.Limit(r.Context()), mws.Offset(r.Context()), campaign)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		answer.Page(w, r, viewAuctions(r, rows), mws.Page(r.Context()), mws.Limit(r.Context()), total)
		return
	}
	seeAll, ok := permit(w, r, "auction.update")
	if !ok {
		return
	}
	viewer, ok := ownerID(w, r)
	if !ok {
		return
	}
	rows, total, err := query.List(r.Context(), mws.Limit(r.Context()), mws.Offset(r.Context()), query.Filter{
		Title:    strings.TrimSpace(q.Get("title")),
		Status:   strings.TrimSpace(q.Get("status")),
		Format:   strings.TrimSpace(q.Get("format")),
		DealType: strings.TrimSpace(q.Get("type")),
		SeeAll:   seeAll,
		ViewerID: viewer,
		SortDir:  request.SortDir(q.Get("sort")),
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Page(w, r, viewAuctions(r, rows), mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// GetAuction возвращает один аукцион.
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
	row, err := access.Ensure(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, viewAuction(r, row))
}

// UpdateAuction заменяет аукцион.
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
	current, err := access.Ensure(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	ext, err := externalIDFor(r, req.ExternalID, current.ExternalID)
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
			IsPrivate:    req.IsPrivate,
			ExternalID:   ext,
		},
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, viewAuction(r, row))
}

// DeleteAuction удаляет аукцион.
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
	if _, err := access.Ensure(r.Context(), id); err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Removed(w, r, command.Delete(r.Context(), id))
}

func readableCampaign(w http.ResponseWriter, r *http.Request, raw string) (*mapping.Campaign, bool) {
	id, err := parseUUID(raw)
	if err != nil {
		answer.Err(w, r, err)
		return nil, false
	}
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return nil, false
	}
	if seeAll {
		row, err := campaignquery.GetAny(r.Context(), id)
		if err != nil {
			answer.Err(w, r, err)
			return nil, false
		}
		return row, true
	}
	caller, ok := ownerID(w, r)
	if !ok {
		return nil, false
	}
	row, err := campaignquery.Get(r.Context(), id, caller)
	if err != nil {
		answer.Err(w, r, err)
		return nil, false
	}
	return row, true
}

func textOf(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

type auctionView struct {
	*mapping.Auction
	ExternalID *uuid.UUID `json:"external_id,omitempty"`
}

func isAdmin(r *http.Request) bool {
	user, ok := mws.UserFromContext(r.Context())
	return ok && user.Role == "admin"
}

func viewAuction(r *http.Request, row *mapping.Auction) *auctionView {
	if row == nil {
		return nil
	}
	if isAdmin(r) {
		return &auctionView{Auction: row, ExternalID: row.ExternalID}
	}
	cp := *row
	cp.ExternalID = nil
	return &auctionView{Auction: &cp}
}

func viewAuctions(r *http.Request, rows []*mapping.Auction) []*auctionView {
	out := make([]*auctionView, len(rows))
	for i, row := range rows {
		out[i] = viewAuction(r, row)
	}
	return out
}

func externalIDFor(r *http.Request, raw string, keep *uuid.UUID) (*uuid.UUID, error) {
	if !isAdmin(r) {
		return keep, nil
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return nil, errValidation("external_id")
	}
	return &id, nil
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
