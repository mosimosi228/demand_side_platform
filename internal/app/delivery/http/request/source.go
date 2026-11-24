package request

// CreateSource — JSON-тело для создания записи справочника источников.
type CreateSource struct {
	SourceID string `json:"source_id" validate:"required,max=255"`
	Name     string `json:"name" validate:"max=255"`
	Status   string `json:"status" validate:"omitempty,oneof=active inactive blocked moderated"`
}

// UpdateSource — JSON-тело для правки или модерации источника.
type UpdateSource struct {
	SourceID string `json:"source_id" validate:"required,max=255"`
	Name     string `json:"name" validate:"max=255"`
	Status   string `json:"status" validate:"required,oneof=active inactive blocked moderated"`
}

// SourceID — id источника в пути.
type SourceID struct {
	ID string `param:"id" validate:"required,uuid4"`
}
