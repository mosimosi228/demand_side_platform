package request

// AuctionID is the path id of the auction to run.
type AuctionID struct {
	ID string `param:"id" validate:"required,uuid4"`
}
