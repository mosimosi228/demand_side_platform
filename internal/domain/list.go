package domain

import "github.com/google/uuid"

// ListKind is a campaign whitelist or blacklist.
type ListKind uint8

const (
	ListWhitelist ListKind = iota + 1
	ListBlacklist
)

// ListType is one campaign list dimension.
type ListType uint8

const (
	ListIP ListType = iota + 1
	ListSite
	ListSpot
	ListDomain
	ListSource
	ListBundle
)

// Source is one traffic source kept for the bid path.
type Source struct {
	ID       uuid.UUID
	SourceID string
	Name     string
	Status   Status
}
