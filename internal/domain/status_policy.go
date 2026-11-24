package domain

import "fmt"

// IsPause reports a start/pause switch between active and inactive.
func IsPause(current, requested string) bool {
	return (current == "active" && requested == "inactive") || (current == "inactive" && requested == "active")
}

// NextStatus decides the stored status.
// A new campaign or creative is always moderated.
// campaign.moderate_status may set active, inactive, blocked or moderated.
// Without that permission an ordinary update becomes moderated.
// keep stores the requested status when the other compared fields did not change
// and the request stays put or only switches active and inactive.
// A regular user cannot set blocked or moderated, and cannot leave those statuses.
// deleted is never a status choice: removal is the delete button.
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
