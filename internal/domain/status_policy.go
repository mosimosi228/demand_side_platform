package domain

import "fmt"

// IsPause сообщает, что статус только переключается между active и inactive.
func IsPause(current, requested string) bool {
	return (current == "active" && requested == "inactive") || (current == "inactive" && requested == "active")
}

// NextStatus выбирает сохраняемый статус.
// Новая кампания или креатив всегда moderated.
// campaign.moderate_status может поставить active, inactive, blocked или moderated.
// Без этого права обычное обновление становится moderated.
// keep сохраняет запрошенный статус, если остальные сравниваемые поля не менялись
// и запрос оставляет статус или только переключает active и inactive.
// Обычный пользователь не ставит blocked и moderated и не выходит из этих статусов.
// deleted — не выбор статуса: удаление только кнопкой Удалить.
func NextStatus(current, requested string, moderate, create, keep bool) (string, error) {
	if requested == "deleted" {
		return "", fmt.Errorf("%w: удаление только кнопкой Удалить", ErrValidation)
	}
	if create {
		return "moderated", nil
	}
	if moderate {
		switch requested {
		case "active", "inactive", "blocked", "moderated":
			return requested, nil
		default:
			return "", fmt.Errorf("%w: status", ErrValidation)
		}
	}
	if keep && (requested == current || IsPause(current, requested)) {
		return requested, nil
	}
	return "moderated", nil
}
