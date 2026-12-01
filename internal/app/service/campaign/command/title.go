package command

import (
	"fmt"
	"time"

	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Owned — кампания владельца для номера в названии.
type Owned struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// TitleFor собирает «Banner #1». Номер — место по времени создания среди owned.
// fresh значит кампании ещё нет в owned: она станет последней.
func TitleFor(format mapping.FormatType, owned []Owned, selfID uuid.UUID, createdAt time.Time, fresh bool) string {
	n := len(owned) + 1
	if !fresh {
		n = 1
		for _, row := range owned {
			if row.ID == selfID {
				continue
			}
			if row.CreatedAt.Before(createdAt) || (row.CreatedAt.Equal(createdAt) && row.ID.String() < selfID.String()) {
				n++
			}
		}
	}
	return fmt.Sprintf("%s #%d", formatLabel(format), n)
}

func formatLabel(format mapping.FormatType) string {
	switch format {
	case mapping.FormatTypeDisplay:
		return "Banner"
	case mapping.FormatTypeVideo:
		return "Video"
	case mapping.FormatTypeNative:
		return "Native"
	case mapping.FormatTypeUrl:
		return "URL"
	default:
		return "Campaign"
	}
}
