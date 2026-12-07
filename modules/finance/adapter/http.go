package adapter

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"ad-network/demand/internal/app/delivery/http/answer"
	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/domain"
	"ad-network/demand/modules/finance/internal/money"
	"ad-network/demand/modules/finance/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/http_processor"
)

const permFull = "finance.full_access"

var allow = mws.HasPermission

type userPath struct {
	ID string `param:"id" validate:"required,uuid4"`
}

type moveBody struct {
	Amount  string `json:"amount" validate:"required"`
	Key     string `json:"idempotency_key" validate:"required,min=1,max=200"`
	Comment string `json:"comment" validate:"max=500"`
}

type balanceJSON struct {
	Free    string `json:"free"`
	Leased  string `json:"leased"`
	Balance string `json:"balance"`
}

type lineJSON struct {
	CampaignID string `json:"campaign_id"`
	Amount     string `json:"amount"`
}

type txJSON struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	Amount      string     `json:"amount"`
	Comment     string     `json:"comment"`
	CreatedAt   time.Time  `json:"created_at"`
	WindowStart *time.Time `json:"window_start,omitempty"`
	Campaigns   []lineJSON `json:"campaigns"`
}

// Mount вешает ручки кошелька на роутер, который уже закрыт RequireAuth.
func Mount(r chi.Router) {
	r.Get("/finance/balance", getBalance)
	r.With(mws.Paginate).Get("/finance/transactions", listTx)
	r.Get("/finance/users/{id}/balance", getUserBalance)
	r.With(mws.Paginate).Get("/finance/users/{id}/transactions", listUserTx)
	r.Post("/finance/users/{id}/credit", postCredit)
	r.Post("/finance/users/{id}/debit", postDebit)
}

func getBalance(w http.ResponseWriter, r *http.Request) {
	id, ok := caller(w, r)
	if !ok {
		return
	}
	writeBalance(w, r, id)
}

func getUserBalance(w http.ResponseWriter, r *http.Request) {
	id, ok := foreign(w, r)
	if !ok {
		return
	}
	writeBalance(w, r, id)
}

func listTx(w http.ResponseWriter, r *http.Request) {
	id, ok := caller(w, r)
	if !ok {
		return
	}
	writeHistory(w, r, id)
}

func listUserTx(w http.ResponseWriter, r *http.Request) {
	id, ok := foreign(w, r)
	if !ok {
		return
	}
	writeHistory(w, r, id)
}

func postCredit(w http.ResponseWriter, r *http.Request) {
	id, body, ok := move(w, r)
	if !ok {
		return
	}
	wal, ok := openWallet(w, r)
	if !ok {
		return
	}
	view, _, err := wal.w.Credit(r.Context(), id, body.micros, body.key, body.comment)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, balanceOf(view))
}

func postDebit(w http.ResponseWriter, r *http.Request) {
	id, body, ok := move(w, r)
	if !ok {
		return
	}
	wal, ok := openWallet(w, r)
	if !ok {
		return
	}
	view, _, err := wal.w.Debit(r.Context(), id, body.micros, body.key, body.comment)
	if errors.Is(err, store.ErrInsufficient) {
		answer.Err(w, r, fmt.Errorf("%w: свободного остатка не хватает", domain.ErrValidation))
		return
	}
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, balanceOf(view))
}

type parsedMove struct {
	micros  int64
	key     string
	comment string
}

func move(w http.ResponseWriter, r *http.Request) (uuid.UUID, parsedMove, bool) {
	id, ok := foreign(w, r)
	if !ok {
		return uuid.Nil, parsedMove{}, false
	}
	var body moveBody
	if err := http_processor.GetSafeJsonBody(&body)(r); err != nil {
		answer.Validation(w, r, err)
		return uuid.Nil, parsedMove{}, false
	}
	micros, err := money.Parse(body.Amount)
	if err != nil || micros <= 0 {
		answer.Err(w, r, fmt.Errorf("%w: amount", domain.ErrValidation))
		return uuid.Nil, parsedMove{}, false
	}
	return id, parsedMove{micros: micros, key: body.Key, comment: body.Comment}, true
}

func writeBalance(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	wal, ok := openWallet(w, r)
	if !ok {
		return
	}
	view, err := wal.w.View(r.Context(), id)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	answer.JSON(w, r, balanceOf(view))
}

func writeHistory(w http.ResponseWriter, r *http.Request, id uuid.UUID) {
	wal, ok := openWallet(w, r)
	if !ok {
		return
	}
	limit := int32(mws.Limit(r.Context()))
	offset := int32(mws.Offset(r.Context()))
	rows, total, err := wal.w.History(r.Context(), id, limit, offset)
	if err != nil {
		answer.Err(w, r, err)
		return
	}
	items := make([]txJSON, 0, len(rows))
	for _, row := range rows {
		lines := make([]lineJSON, 0, len(row.Campaigns))
		for _, line := range row.Campaigns {
			lines = append(lines, lineJSON{CampaignID: line.Campaign.String(), Amount: money.Format(line.Micros)})
		}
		if lines == nil {
			lines = []lineJSON{}
		}
		items = append(items, txJSON{
			ID: row.ID.String(), Kind: row.Kind, Amount: money.Format(row.Micros), Comment: row.Comment,
			CreatedAt: row.Created, WindowStart: row.Window, Campaigns: lines,
		})
	}
	answer.JSON(w, r, map[string]any{
		"lists": items,
		"page":  mws.Page(r.Context()),
		"limit": mws.Limit(r.Context()),
		"total": total,
	})
}

func balanceOf(view store.Balance) balanceJSON {
	return balanceJSON{
		Free:    money.Format(view.Free),
		Leased:  money.Format(view.Leased),
		Balance: money.Format(view.Total()),
	}
}

func openWallet(w http.ResponseWriter, r *http.Request) (*walletCaller, bool) {
	wal := current.Load()
	if wal == nil {
		answer.Err(w, r, errors.New("finance is not open"))
		return nil, false
	}
	return &walletCaller{w: wal}, true
}

// walletCaller держит методы, чтобы http не тащил лишние поля.
type walletCaller struct {
	w interface {
		Credit(ctx context.Context, user uuid.UUID, micros int64, key, comment string) (store.Balance, bool, error)
		Debit(ctx context.Context, user uuid.UUID, micros int64, key, comment string) (store.Balance, bool, error)
		View(ctx context.Context, user uuid.UUID) (store.Balance, error)
		History(ctx context.Context, user uuid.UUID, limit, offset int32) ([]store.Tx, int64, error)
	}
}

func caller(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	user, ok := mws.UserFromContext(r.Context())
	if !ok || user.ID == "" {
		answer.Err(w, r, fmt.Errorf("%w: user is required", domain.ErrValidation))
		return uuid.Nil, false
	}
	id, err := uuid.Parse(user.ID)
	if err != nil {
		answer.Err(w, r, fmt.Errorf("%w: user id", domain.ErrValidation))
		return uuid.Nil, false
	}
	return id, true
}

func foreign(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	allowed, err := allow(r.Context(), permFull)
	if err != nil {
		answer.Err(w, r, err)
		return uuid.Nil, false
	}
	if !allowed {
		answer.Err(w, r, domain.ErrNotFound)
		return uuid.Nil, false
	}
	var path userPath
	if err = http_processor.GetSafeQuery(&path)(r); err != nil {
		answer.Validation(w, r, err)
		return uuid.Nil, false
	}
	id, err := uuid.Parse(path.ID)
	if err != nil {
		answer.Err(w, r, fmt.Errorf("%w: id", domain.ErrValidation))
		return uuid.Nil, false
	}
	return id, true
}
