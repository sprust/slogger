package json_helper

import (
	"bytes"
	"encoding/json"
)

// IsNullJson says whether raw holds no value: nothing at all, or null.
func IsNullJson(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)

	return len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null"))
}

// IsEmptyJson says whether raw holds no data: no value, an empty array or an empty object.
func IsEmptyJson(raw []byte) bool {
	if IsNullJson(raw) {
		return true
	}

	trimmed := bytes.TrimSpace(raw)
	first, last := trimmed[0], trimmed[len(trimmed)-1]

	if !(first == '[' && last == ']') && !(first == '{' && last == '}') {
		return false
	}

	return len(bytes.TrimSpace(trimmed[1:len(trimmed)-1])) == 0
}

// IsObjectJson says whether raw holds a valid JSON object, the only shape the JSON column takes.
func IsObjectJson(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)

	return len(trimmed) >= 2 && trimmed[0] == '{' && trimmed[len(trimmed)-1] == '}' && json.Valid(trimmed)
}
