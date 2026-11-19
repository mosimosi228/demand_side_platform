package source

import (
	"context"
	"fmt"

	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// List returns the source dictionary for the console.
func List(ctx context.Context) ([]*mapping.Source, error) {
	if db.Q == nil {
		return nil, fmt.Errorf("%w: source", domain.ErrNotFound)
	}
	return db.Q.ListSources(ctx)
}

// Resolve returns the source from cache. A miss inserts it as moderated.
func Resolve(ctx context.Context, sourceID, name string) (domain.Source, error) {
	return infracache.Source(sourceID, func() (domain.Source, error) {
		if db.Q == nil {
			return domain.Source{}, fmt.Errorf("%w: source", domain.ErrNotFound)
		}

		row, err := db.Q.CreateSource(ctx, mapping.CreateSourceParams{
			SourceID: sourceID,
			Name:     name,
		})

		if err != nil || row == nil {
			return domain.Source{}, err
		}

		return sourceOf(row), nil
	})
}

// SetStatus stores a moderation status and replaces the cache entry.
func SetStatus(ctx context.Context, id uuid.UUID, status domain.Status) (domain.Source, error) {
	if db.Q == nil {
		return domain.Source{}, fmt.Errorf("%w: source", domain.ErrNotFound)
	}

	row, err := db.Q.SetSourceStatus(ctx, mapping.SetSourceStatusParams{
		ID:     id,
		Status: statusTo(status),
	})

	if err != nil || row == nil {
		return domain.Source{}, err
	}

	item := sourceOf(row)
	infracache.RememberSource(item)

	return item, nil
}

// Remember puts a source in the cache without writing the database.
func Remember(item domain.Source) {
	infracache.RememberSource(item)
}

func sourceOf(row *mapping.Source) domain.Source {
	return domain.Source{
		ID:       row.ID,
		SourceID: row.SourceID,
		Name:     row.Name,
		Status:   statusOf(row.Status),
	}
}

func statusOf(status mapping.StatusType) domain.Status {
	switch status {
	case mapping.StatusTypeActive:
		return domain.StatusActive
	case mapping.StatusTypeInactive:
		return domain.StatusInactive
	case mapping.StatusTypeBlocked:
		return domain.StatusBlocked
	case mapping.StatusTypeDeleted:
		return domain.StatusDeleted
	case mapping.StatusTypeModerated:
		return domain.StatusModerated
	default:
		return 0
	}
}

func statusTo(status domain.Status) mapping.StatusType {
	switch status {
	case domain.StatusActive:
		return mapping.StatusTypeActive
	case domain.StatusInactive:
		return mapping.StatusTypeInactive
	case domain.StatusBlocked:
		return mapping.StatusTypeBlocked
	case domain.StatusDeleted:
		return mapping.StatusTypeDeleted
	case domain.StatusModerated:
		return mapping.StatusTypeModerated
	default:
		return mapping.StatusTypeModerated
	}
}
