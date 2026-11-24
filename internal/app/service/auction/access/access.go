package access

import (
	"context"

	"ad-network/demand/internal/app/delivery/http/mws"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Allowed сообщает, может ли вызывающий из консоли видеть аукцион.
func Allowed(isPrivate, canUpdate, linked bool) bool {
	return !isPrivate || canUpdate || linked
}

// Visible сообщает, может ли вызывающий в ctx видеть строку аукциона.
func Visible(ctx context.Context, row *mapping.Auction) (bool, error) {
	if row == nil {
		return false, nil
	}
	if !row.IsPrivate {
		return true, nil
	}
	canUpdate, err := mws.HasPermission(ctx, "auction.update")
	if err != nil {
		return false, err
	}
	if canUpdate {
		return true, nil
	}
	userID, ok := userUUID(ctx)
	if !ok || db.Q == nil {
		return false, nil
	}
	linked, err := db.Q.HasAuctionUser(ctx, mapping.HasAuctionUserParams{
		AuctionID: row.ID,
		UserID:    userID,
	})
	if err != nil {
		return false, err
	}
	return linked, nil
}

// Ensure возвращает аукцион, если вызывающий может его видеть. Иначе not found.
func Ensure(ctx context.Context, id uuid.UUID) (*mapping.Auction, error) {
	if db.Q == nil {
		return nil, domain.ErrNotFound
	}
	row, err := db.Q.GetAuction(ctx, id)
	if err != nil {
		return nil, db.MapRead(err)
	}
	ok, err := Visible(ctx, row)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrNotFound
	}
	return row, nil
}

func userUUID(ctx context.Context) (uuid.UUID, bool) {
	user, ok := mws.UserFromContext(ctx)
	if !ok || user.ID == "" {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(user.ID)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}
