package request

// CreateNativeAssetType — свой код для одного аукциона.
type CreateNativeAssetType struct {
	AuctionID string `json:"auction_id" validate:"required,uuid4"`
	Code      int32  `json:"code" validate:"required,gte=500"`
	Kind      string `json:"kind" validate:"required,oneof=title text sponsored cta rating likes downloads price sale_price phone address display_url html icon image video"`
	Name      string `json:"name" validate:"required,min=1"`
}

// ListNativeAssetTypes при необходимости ограничивает свои коды.
type ListNativeAssetTypes struct {
	AuctionID string `query:"auction_id" validate:"omitempty,uuid4"`
}

// UpdateNativeAssetType переименовывает код, принадлежащий аукциону.
type UpdateNativeAssetType struct {
	Name string `json:"name" validate:"required,min=1"`
}

// DeleteNativeAssetType — id в пути.
type DeleteNativeAssetType struct {
	ID string `param:"id" validate:"required,uuid4"`
}
