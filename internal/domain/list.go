package domain

import "github.com/google/uuid"

// ListKind — вайтлист или блеклист кампании.
type ListKind uint8

const (
	ListWhitelist ListKind = iota + 1
	ListBlacklist
)

// ListType — одно измерение списка кампании.
type ListType uint8

const (
	ListIP ListType = iota + 1
	ListSite
	ListSpot
	ListDomain
	ListSource
	ListBundle
	ListKeyword
)

// Source — один источник трафика для bid path.
type Source struct {
	ID       uuid.UUID
	SourceID string
	Name     string
	Status   Status
}
