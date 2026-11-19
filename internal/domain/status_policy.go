package domain

import "fmt"

// NextStatus decides the stored status.
// A new campaign or creative is always moderated.
// campaign.moderate_status may set active, inactive, blocked or moderated.
// Without that permission the status can change only while it is active or inactive, and only between those two.
// deleted is never a status choice: removal is the delete button.
func NextStatus(current, requested string, moderate, create bool) (string, error) {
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
	if current != "active" && current != "inactive" {
		if requested != current {
			return "", fmt.Errorf("%w: статус меняет только campaign.moderate_status", ErrForbidden)
		}
		return current, nil
	}
	if requested != "active" && requested != "inactive" {
		return "", fmt.Errorf("%w: статус меняет только campaign.moderate_status", ErrForbidden)
	}
	return requested, nil
}
