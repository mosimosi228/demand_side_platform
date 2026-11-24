package request

// AuctionID — id аукциона в пути, который нужно прогнать.
type AuctionID struct {
	ID string `param:"id" validate:"required,uuid4"`
}
