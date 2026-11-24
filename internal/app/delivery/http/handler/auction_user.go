package handler

import (
	"errors"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/app/delivery/http/request"
	"ad-network/demand/internal/app/service/auction/access"
	"ad-network/demand/internal/app/service/auctionuser"

	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
	"github.com/mosimosi228/kit/iam"
)

type auctionUserRow struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at"`
}

// ListAuctionUsers возвращает людей, привязанных к закрытому аукциону.
func ListAuctionUsers(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteAuction
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := access.Ensure(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if !row.IsPrivate {
		answer.Err(w, r, errValidation("аукцион не приватный"))
		return
	}
	items, total, err := auctionuser.List(r.Context(), id, mws.Limit(r.Context()), mws.Offset(r.Context()))
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	client := iam.GetClient()
	out := make([]auctionUserRow, 0, len(items))
	for _, item := range items {
		person := auctionUserRow{
			UserID:    item.UserID.String(),
			CreatedAt: item.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if client != nil {
			loaded, err := client.GetUser(r.Context(), item.UserID.String())
			if err == nil {
				person.Email = loaded.Email
				person.Username = loaded.Username
			}
		}
		out = append(out, person)
	}
	answer.Page(w, r, out, mws.Page(r.Context()), mws.Limit(r.Context()), total)
}

// AddAuctionUser связывает человека с закрытым аукционом.
func AddAuctionUser(w http.ResponseWriter, r *http.Request) {
	var path request.DeleteAuction
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	var req request.AddAuctionUser
	if err := http_processor.GetSafeJsonBody(&req)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	userID, err := parseUUID(req.UserID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := access.Ensure(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if !row.IsPrivate {
		answer.Err(w, r, errValidation("аукцион не приватный"))
		return
	}
	if err := requireActiveOrgPerson(r, userID); err != nil {
		answer.Err(w, r, err)
		return
	}
	if err := auctionuser.Grant(r.Context(), id, userID); err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, map[string]bool{"ok": true})
}

// RemoveAuctionUser отвязывает человека и блокирует его кампании на этом аукционе.
func RemoveAuctionUser(w http.ResponseWriter, r *http.Request) {
	var path request.AuctionUserPath
	if err := http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return
	}
	id, err := parseUUID(path.ID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	userID, err := parseUUID(path.UserID)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	row, err := access.Ensure(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	if !row.IsPrivate {
		answer.Err(w, r, errValidation("аукцион не приватный"))
		return
	}
	answer.Removed(w, r, auctionuser.RemoveAndBlock(r.Context(), id, userID))
}

func requireActiveOrgPerson(r *http.Request, userID uuid.UUID) error {
	client := iam.GetClient()
	if client == nil {
		return errors.New("iam client is not configured")
	}
	loaded, err := client.GetUser(r.Context(), userID.String())
	if errors.Is(err, iam.ErrNotFound) {
		return errValidation("user_id")
	}
	if err != nil {
		return err
	}
	if loaded.Status != "active" {
		return errValidation("user_id")
	}
	for _, membership := range loaded.Memberships {
		if membership.OrgID == client.OrgID && membership.Status == "active" {
			return nil
		}
	}
	return errValidation("user_id")
}
