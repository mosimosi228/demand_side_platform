package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/campaign/command"
	"ad-network/demand/internal/app/service/campaign/query"
	"ad-network/demand/internal/domain"
	mapping "ad-network/demand/internal/infra/db/maps"

	"github.com/go-chi/render"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

// CreateCampaign вставляет кампанию.
func CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req request.CreateCampaign
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	cats, err := categories(req.Categories)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	caller, ok := ownerID(w, r)
	if !ok {
		return
	}
	if !callerEmailVerified(r) {
		_ = render.Render(w, r, answer.ErrCode(http.StatusForbidden, "email_unverified", "Подтвердите почту, чтобы создать кампанию"))
		return
	}
	updateAll, ok := permit(w, r, "campaign.update_all")
	if !ok {
		return
	}
	status, err := domain.NextStatus("", req.Status, false, true, false)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	owner, ok := chosenOwner(w, r, req.OwnerID, caller, updateAll)
	if !ok {
		return
	}
	name, err := campaignName(r.Context(), owner, mapping.FormatType(req.Format), req.Title, uuid.Nil, time.Time{}, true)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Create(r.Context(), command.CreateInput{
		Title:                textOf(name),
		Format:               mapping.FormatType(req.Format),
		Status:               mapping.StatusType(status),
		PaymentModel:         mapping.PaymentModelType(req.PaymentModel),
		CreativeRotationType: mapping.CreativeRotationType(req.CreativeRotationType),
		CPM:                  req.CPM,
		Categories:           cats,
		OwnerID:              owner,
	})
	answer.SendCreated(w, r, row, err)
}

// ListCampaigns возвращает страницу кампаний.
func ListCampaigns(w http.ResponseWriter, r *http.Request) {
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return
	}
	q := r.URL.Query()
	var owner *uuid.UUID
	if seeAll {
		if raw := strings.TrimSpace(q.Get("owner_id")); raw != "" {
			id, err := parseUUID(raw)
			if err != nil {
				answer.Err(w, r, err)
				return
			}
			owner = &id
		}
	} else {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		owner = &caller
	}
	var auctionID *uuid.UUID
	if raw := strings.TrimSpace(q.Get("auction_id")); raw != "" {
		id, err := parseUUID(raw)
		if err != nil {
			answer.Err(w, r, err)
			return
		}
		auctionID = &id
	}
	rows, total, err := query.List(r.Context(), mws.Limit(r.Context()), mws.Offset(r.Context()), query.Filter{
		Title:     strings.TrimSpace(q.Get("title")),
		Status:    strings.TrimSpace(q.Get("status")),
		Format:    strings.TrimSpace(q.Get("format")),
		OwnerID:   owner,
		AuctionID: auctionID,
		SortDir:   request.SortDir(q.Get("sort")),
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.Page(w, r, rows, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// GetCampaign возвращает одну кампанию.
func GetCampaign(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaign
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return
	}
	var row *mapping.Campaign
	if seeAll {
		row, err = query.GetAny(r.Context(), id)
	} else {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		row, err = query.Get(r.Context(), id, caller)
	}
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// UpdateCampaign заменяет кампанию.
func UpdateCampaign(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteCampaign
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.CreateCampaign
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
	caller, ok := ownerID(w, r)
	if !ok {
		return
	}
	updateAll, ok := permit(w, r, "campaign.update_all")
	if !ok {
		return
	}
	moderate, ok := permit(w, r, "campaign.moderate_status")
	if !ok {
		return
	}
	var current *mapping.Campaign
	if updateAll {
		current, err = query.GetAny(r.Context(), id)
	} else {
		current, err = query.Get(r.Context(), id, caller)
	}
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	owner := caller
	if current.OwnerID != nil {
		owner = *current.OwnerID
	}
	if req.OwnerID != "" {
		chosen, ok := chosenOwner(w, r, req.OwnerID, caller, updateAll)
		if !ok {
			return
		}
		owner = chosen
	}
	if owner == uuid.Nil {
		answer.Err(w, r, errValidation("owner_id"))
		return
	}
	name, err := campaignName(r.Context(), owner, current.Format, req.Title, current.ID, current.CreatedAt, false)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	req.Title = name
	status, err := domain.NextStatus(string(current.Status), req.Status, moderate, false, campaignSame(current, req, cats, owner))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := command.Update(r.Context(), command.UpdateInput{
		ID:  id,
		Any: updateAll,
		CreateInput: command.CreateInput{
			Title:                textOf(req.Title),
			Format:               mapping.FormatType(req.Format),
			Status:               mapping.StatusType(status),
			PaymentModel:         mapping.PaymentModelType(req.PaymentModel),
			CreativeRotationType: mapping.CreativeRotationType(req.CreativeRotationType),
			CPM:                  req.CPM,
			Categories:           cats,
			OwnerID:              owner,
		},
	})
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, row)
}

// DeleteCampaign удаляет кампанию.
func DeleteCampaign(w http.ResponseWriter, r *http.Request) {
	var req request.DeleteCampaign
	if err := http_processor.GetSafeQuery(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(req.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	deleteAll, ok := permit(w, r, "campaign.delete_all")
	if !ok {
		return
	}
	var owner *uuid.UUID
	if !deleteAll {
		caller, ok := ownerID(w, r)
		if !ok {
			return
		}
		owner = &caller
	}
	answer.Removed(w, r, command.Delete(r.Context(), id, owner))
}

func campaignSame(current *mapping.Campaign, req request.CreateCampaign, cats []mapping.IabCategoryType, owner uuid.UUID) bool {
	if textOf(req.Title) != current.Title {
		return false
	}
	if mapping.FormatType(req.Format) != current.Format || mapping.PaymentModelType(req.PaymentModel) != current.PaymentModel || mapping.CreativeRotationType(req.CreativeRotationType) != current.CreativeRotationType {
		return false
	}
	if len(cats) != len(current.Categories) {
		return false
	}
	for i := range cats {
		if cats[i] != current.Categories[i] {
			return false
		}
	}
	if current.OwnerID == nil || *current.OwnerID != owner {
		return false
	}
	return true
}

func callerEmailVerified(r *http.Request) bool {
	user, ok := mws.UserFromContext(r.Context())
	return ok && user != nil && user.EmailVerified
}

func ownerID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	user, ok := mws.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		answer.Err(w, r, errValidation("user is required"))
		return uuid.Nil, false
	}
	id, err := uuid.Parse(user.ID)
	if err != nil {
		answer.Err(w, r, errValidation("user id"))
		return uuid.Nil, false
	}
	return id, true
}

func permit(w http.ResponseWriter, r *http.Request, name string) (bool, bool) {
	allowed, err := mws.HasPermission(r.Context(), name)
	if err != nil {
		answer.Err(w, r, err)
		return false, false
	}
	return allowed, true
}

func chosenOwner(w http.ResponseWriter, r *http.Request, raw string, caller uuid.UUID, updateAll bool) (uuid.UUID, bool) {
	if strings.TrimSpace(raw) == "" {
		return caller, true
	}
	if !updateAll {
		answer.Err(w, r, errForbidden("owner_id"))
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		answer.Err(w, r, errValidation("owner_id"))
		return uuid.Nil, false
	}
	return id, true
}

func campaignName(ctx context.Context, owner uuid.UUID, format mapping.FormatType, raw string, self uuid.UUID, created time.Time, fresh bool) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw != "" {
		return raw, nil
	}
	owned, err := query.OwnerCreated(ctx, owner)
	if err != nil {
		return "", err
	}
	return command.TitleFor(format, owned, self, created, fresh), nil
}
