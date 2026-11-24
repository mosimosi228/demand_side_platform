package request

import (
	"encoding/json"
	"fmt"
	"strings"
)

// filled сообщает, что необязательная строка не пустая.
func filled(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}

// jsonDoc принимает пустое тело или JSON-значение.
func jsonDoc(raw json.RawMessage) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if !json.Valid(raw) {
		return fmt.Errorf("pixels: must be json")
	}
	return nil
}
