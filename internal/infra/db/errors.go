package db

import (
	"errors"
	"regexp"

	"ad-network/demand/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var referencedTable = regexp.MustCompile(`from table "([a-z0-9_]+)"`)

// MapRead превращает отсутствующую строку в not found.
func MapRead(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// MapWrite превращает ошибки уникальности и внешнего ключа в ошибки домена.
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

// Removed разбирает удаление: нет строки — not found, внешний ключ — строка ещё используется.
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

// tableFrom читает таблицу-ссылку из ошибки внешнего ключа.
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
