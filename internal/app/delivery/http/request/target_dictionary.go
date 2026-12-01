package request

// ListTargetDictionaries выбирает страницу одного справочника.
type ListTargetDictionaries struct {
	Dimension string `query:"dimension" validate:"required"`
	Q         string `query:"q"`
}

// TargetDictionaryItem — справочник и строка в пути.
type TargetDictionaryItem struct {
	Dimension string `param:"dimension" validate:"required"`
	ID        string `param:"id" validate:"required,numeric"`
}

// UpdateTargetDictionaryName — подпись и статус. Подпись пишется только у страны и языка.
type UpdateTargetDictionaryName struct {
	Name   string `json:"name"`
	Status string `json:"status" validate:"omitempty,oneof=active inactive blocked moderated"`
}
