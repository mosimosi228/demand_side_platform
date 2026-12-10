package request

// AuctionID — id аукциона в пути, который нужно прогнать.
type AuctionID struct {
	ID string `param:"id" validate:"required,uuid4"`
}

// AuctionAsk — формат и id в пути POST /{format}/ask/{id}.
type AuctionAsk struct {
	Format string `param:"format" validate:"required,oneof=url video native display"`
	ID     string `param:"id" validate:"required,uuid4"`
}
