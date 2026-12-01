package command

import (
	"fmt"
	"time"

	"ad-network/demand/internal/infra/db/maps"
	"github.com/google/uuid"
)

// Stamp — аукцион для номера в названии. Список общий, без владельца.
type Stamp struct {
	ID        uuid.UUID
	CreatedAt time.Time
}

// TitleFor собирает «Banner Auction #1». Номер — место по времени создания среди всех аукционов.
// fresh значит аукциона ещё нет в rows: он станет последним.
func TitleFor(format mapping.FormatType, rows []Stamp, selfID uuid.UUID, createdAt time.Time, fresh bool) string {
	n := len(rows) + 1
	if !fresh {
		n = 1
		for _, row := range rows {
			if row.ID == selfID {
				continue
			}
			if row.CreatedAt.Before(createdAt) || (row.CreatedAt.Equal(createdAt) && row.ID.String() < selfID.String()) {
				n++
			}
		}
	}
	return fmt.Sprintf("%s Auction #%d", formatLabel(format), n)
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
		return "Auction"
	}
}
