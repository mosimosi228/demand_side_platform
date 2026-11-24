package request

// CreateSource is the JSON body for creating a source dictionary entry.
type CreateSource struct {
	SourceID string `json:"source_id" validate:"required,max=255"`
	Name     string `json:"name" validate:"max=255"`
	Status   string `json:"status" validate:"omitempty,oneof=active inactive blocked moderated"`
}

// UpdateSource is the JSON body for editing or moderating a source.
type UpdateSource struct {
	SourceID string `json:"source_id" validate:"required,max=255"`
	Name     string `json:"name" validate:"max=255"`
	Status   string `json:"status" validate:"required,oneof=active inactive blocked moderated"`
}

// SourceID is the path id of a source.
type SourceID struct {
	ID string `param:"id" validate:"required,uuid4"`
}
