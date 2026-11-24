package auctionuser

import (
	"context"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Grant adds a user to a private auction. Repeat is a no-op.
func Grant(ctx context.Context, auctionID, userID uuid.UUID) error {
	if db.Q == nil {
		return domain.ErrNotFound
	}
	return db.Q.AddAuctionUser(ctx, mapping.AddAuctionUserParams{AuctionID: auctionID, UserID: userID})
}

// GrantOwners copies owner_id of campaigns already on the auction into auction_users.
func GrantOwners(ctx context.Context, auctionID uuid.UUID) error {
	if db.Q == nil {
		return domain.ErrNotFound
	}
	owners, err := db.Q.ListCampaignOwnerIDsByAuction(ctx, auctionID)
	if err != nil {
		return err
	}
	for _, owner := range owners {
		if owner == nil || *owner == uuid.Nil {
			continue
		}
		if err := Grant(ctx, auctionID, *owner); err != nil {
			return err
		}
	}
	return nil
}

// GrantOnPrivateAuctions adds userID to every private auction the campaign is linked to.
func GrantOnPrivateAuctions(ctx context.Context, campaignID, userID uuid.UUID) error {
	if db.Q == nil || userID == uuid.Nil {
		return nil
	}
	ids, err := db.Q.ListPrivateAuctionIDsByCampaign(ctx, campaignID)
	if err != nil {
		return err
	}
	for _, auctionID := range ids {
		if err := Grant(ctx, auctionID, userID); err != nil {
			return err
		}
	}
	return nil
}

// Wipe removes every user row of an auction.
func Wipe(ctx context.Context, auctionID uuid.UUID) error {
	if db.Q == nil {
		return domain.ErrNotFound
	}
	return db.Q.DeleteAuctionUsers(ctx, auctionID)
}

// RemoveAndBlock drops the user and sets blocked on their campaigns on this auction and those campaigns' creatives.
func RemoveAndBlock(ctx context.Context, auctionID, userID uuid.UUID) error {
	if db.Q == nil {
		return domain.ErrNotFound
	}
	n, err := db.Q.DeleteAuctionUser(ctx, mapping.DeleteAuctionUserParams{AuctionID: auctionID, UserID: userID})
	if err = db.Removed(n, err); err != nil {
		return err
	}
	owner := userID
	if err := db.Q.BlockCampaignsByAuctionOwner(ctx, mapping.BlockCampaignsByAuctionOwnerParams{
		OwnerID:   &owner,
		AuctionID: auctionID,
	}); err != nil {
		return err
	}
	if err := db.Q.BlockCreativesByAuctionOwner(ctx, mapping.BlockCreativesByAuctionOwnerParams{
		OwnerID:   &owner,
		AuctionID: auctionID,
	}); err != nil {
		return err
	}
	return campaignstore.Reload(ctx)
}

// Linked reports whether userID is on the auction.
func Linked(ctx context.Context, auctionID, userID uuid.UUID) (bool, error) {
	if db.Q == nil {
		return false, nil
	}
	return db.Q.HasAuctionUser(ctx, mapping.HasAuctionUserParams{AuctionID: auctionID, UserID: userID})
}
