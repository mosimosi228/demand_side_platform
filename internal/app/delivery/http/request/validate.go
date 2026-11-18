package request

import (
	"encoding/json"
	"fmt"
	"strings"
)

// filled reports a non-blank optional string.
func filled(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}

// jsonDoc accepts an empty body or a JSON value.
func jsonDoc(raw json.RawMessage) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if !json.Valid(raw) {
		return fmt.Errorf("pixels: must be json")
	}
	return nil
}
