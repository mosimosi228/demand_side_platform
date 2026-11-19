package db

import (
	"errors"
	"regexp"

	"ad-network/demand/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var referencedTable = regexp.MustCompile(`from table "([a-z0-9_]+)"`)

// MapRead turns a missing row into not found.
func MapRead(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// MapWrite turns unique and foreign-key failures into domain errors.
func MapWrite(err error) error {
	switch {
	case err == nil:
		return nil
	case isCode(err, "23505"):
		return domain.ErrConflict
	case isCode(err, "23503"):
		return domain.ErrReference
	default:
		return err
	}
}

// Removed maps a delete: no row is not found, a foreign key means the row is in use.
func Removed(n int64, err error) error {
	if err != nil {
		mapped := MapWrite(err)
		if errors.Is(mapped, domain.ErrReference) {
			return &domain.InUseError{Ref: tableFrom(err)}
		}
		return mapped
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// tableFrom reads the referencing table from a foreign-key error.
func tableFrom(err error) string {
	var pe *pgconn.PgError
	if !errors.As(err, &pe) {
		return ""
	}
	if m := referencedTable.FindStringSubmatch(pe.Detail); len(m) == 2 {
		return m[1]
	}
	return ""
}

func isCode(err error, code string) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == code
}
