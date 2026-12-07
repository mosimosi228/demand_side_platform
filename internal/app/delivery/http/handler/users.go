package handler

import (
	"errors"
	"net/http"

	"ad-network/demand/internal/app/delivery/http/answer"

	"github.com/go-chi/render"
	"github.com/mosimosi228/kit/iam"
)

type iamPerson struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

// userListAllowed пускает список людей для владельца кампании и для финансов.
func userListAllowed(seeAll, updateAll, auctionUpdate, finance bool) bool {
	return seeAll || updateAll || auctionUpdate || finance
}

// ListUsers возвращает активных людей организации IAM для поля владельца.
func ListUsers(w http.ResponseWriter, r *http.Request) {
	seeAll, ok := permit(w, r, "campaign.see_all")
	if !ok {
		return
	}
	updateAll, ok := permit(w, r, "campaign.update_all")
	if !ok {
		return
	}
	auctionUpdate, ok := permit(w, r, "auction.update")
	if !ok {
		return
	}
	finance, ok := permit(w, r, "finance.full_access")
	if !ok {
		return
	}
	if !userListAllowed(seeAll, updateAll, auctionUpdate, finance) {
		answer.Err(w, r, errForbidden("users"))
		return
	}
	client := iam.GetClient()
	if client == nil {
		_ = render.Render(w, r, answer.ErrInternalError(errors.New("iam client is not configured")))
		return
	}
	const pageSize = 100
	lists := make([]iamPerson, 0)
	for page := 1; ; page++ {
		out, err := client.ListUsers(r.Context(), iam.ListUsersFilter{
			OrgID:  client.OrgID,
			Status: "active",
			Page:   page,
			Limit:  pageSize,
		})
		if err != nil {
			_ = render.Render(w, r, answer.ErrBadGateway(err))
			return
		}
		for _, user := range out.Lists {
			lists = append(lists, iamPerson{ID: user.ID, Email: user.Email, Username: user.Username})
		}
		if len(out.Lists) == 0 || int64(page*pageSize) >= out.Total {
			break
		}
	}
	answer.JSON(w, r, map[string]any{"lists": lists})
}
