package request

// CreateNativeAssetType is a custom code for one auction.
type CreateNativeAssetType struct {
	AuctionID string `json:"auction_id" validate:"required,uuid4"`
	Code      int32  `json:"code" validate:"required,gte=500"`
	Kind      string `json:"kind" validate:"required,oneof=title text sponsored cta rating likes downloads price sale_price phone address display_url html icon image video"`
	Name      string `json:"name" validate:"required,min=1"`
}

// ListNativeAssetTypes optionally scopes custom codes.
type ListNativeAssetTypes struct {
	AuctionID string `query:"auction_id" validate:"omitempty,uuid4"`
}

// UpdateNativeAssetType renames an auction-owned code.
type UpdateNativeAssetType struct {
	Name string `json:"name" validate:"required,min=1"`
}

// DeleteNativeAssetType is the path id.
type DeleteNativeAssetType struct {
	ID string `param:"id" validate:"required,uuid4"`
}
