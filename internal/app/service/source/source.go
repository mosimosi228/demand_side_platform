package source

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/domain"
	infracache "ad-network/demand/internal/infra/cache"
	"ad-network/demand/internal/infra/db"
	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/mosimosi228/kit/eventbus"
)

// List возвращает справочник источников для консоли.
func List(ctx context.Context) ([]*mapping.Source, error) {
	if db.Q == nil {
		return nil, fmt.Errorf("%w: source", domain.ErrNotFound)
	}
	return db.Q.ListSources(ctx)
}

// Lookup находит существующий источник без создания строки и без записи в кеш.
func Lookup(ctx context.Context, sourceID string) (domain.Source, bool, error) {
	if sourceID == "" {
		return domain.Source{}, false, nil
	}
	if cached, ok := infracache.PeekSource(sourceID); ok {
		return cached, true, nil
	}
	if db.Q == nil {
		return domain.Source{}, false, nil
	}
	row, err := db.Q.GetSourceBySourceID(ctx, sourceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Source{}, false, nil
	}
	if err != nil || row == nil {
		return domain.Source{}, false, err
	}
	return sourceOf(row), true, nil
}

// Create вставляет новый источник из консоли и кладёт его в кеш.
func Create(ctx context.Context, sourceID, name string, status mapping.StatusType) (*mapping.Source, error) {
	if db.Q == nil {
		return nil, fmt.Errorf("%w: source", domain.ErrNotFound)
	}
	sourceID = strings.TrimSpace(sourceID)
	name = strings.TrimSpace(name)
	if sourceID == "" {
		return nil, fmt.Errorf("%w: source_id", domain.ErrValidation)
	}
	if status == "" {
		status = mapping.StatusTypeModerated
	}
	row, err := db.Q.InsertSource(ctx, mapping.InsertSourceParams{
		SourceID: sourceID,
		Name:     name,
		Status:   status,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	infracache.RememberSource(sourceOf(row))
	fanoutSource(row.SourceID)
	return row, nil
}

// Update правит существующий источник и обновляет его запись в кеше.
func Update(ctx context.Context, id uuid.UUID, sourceID, name string, status mapping.StatusType) (*mapping.Source, error) {
	if db.Q == nil {
		return nil, fmt.Errorf("%w: source", domain.ErrNotFound)
	}
	sourceID = strings.TrimSpace(sourceID)
	name = strings.TrimSpace(name)
	if sourceID == "" {
		return nil, fmt.Errorf("%w: source_id", domain.ErrValidation)
	}
	old, err := db.Q.GetSource(ctx, id)
	if err != nil {
		return nil, db.MapRead(err)
	}
	row, err := db.Q.UpdateSource(ctx, mapping.UpdateSourceParams{
		ID:       id,
		SourceID: sourceID,
		Name:     name,
		Status:   status,
	})
	if err != nil {
		return nil, db.MapWrite(err)
	}
	if old != nil && old.SourceID != row.SourceID {
		infracache.InvalidateSource(old.SourceID)
		fanoutSource(old.SourceID)
	}
	infracache.RememberSource(sourceOf(row))
	fanoutSource(row.SourceID)
	return row, nil
}

// Delete удаляет источник, снимает его из кеша и чистит ссылки в списках кампаний.
func Delete(ctx context.Context, id uuid.UUID) error {
	if db.Q == nil {
		return fmt.Errorf("%w: source", domain.ErrNotFound)
	}
	row, err := db.Q.DeleteSource(ctx, id)
	if err != nil {
		return db.MapRead(err)
	}
	if row != nil {
		infracache.InvalidateSource(row.SourceID)
		fanoutSource(row.SourceID)
	}
	if err := db.Q.DeleteCampaignListsByTypeValue(ctx, mapping.DeleteCampaignListsByTypeValueParams{
		Type:  mapping.CampaignListTypeSource,
		Value: id.String(),
	}); err != nil {
		return err
	}
	if err := campaignlist.Reload(ctx); err != nil {
		return err
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntityCampaignList, EntityID: id})
	return nil
}

// Resolve возвращает источник из кеша. Промах вставляет его как moderated.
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

// SetStatus сохраняет статус модерации и подменяет запись в кеше.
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
	fanoutSource(item.SourceID)

	return item, nil
}

func fanoutSource(sourceID string) {
	if sourceID == "" {
		return
	}
	bus.Fanout(eventbus.Message{Entity: domain.EntitySource, EntityID: sourceID})
}

// Remember кладёт источник в кеш без записи в базу.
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
