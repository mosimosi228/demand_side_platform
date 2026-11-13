package query

type Paginate struct {
	Page  int `query:"page" default:"1" validate:"min=1,max=999"`
	Limit int `query:"limit" default:"100" validate:"min=1,max=500"`
}
