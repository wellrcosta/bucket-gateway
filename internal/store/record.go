package store

import (
	"encoding/json"
	"strconv"
)

const fieldID = "id"

type Record map[string]any

func (r Record) ID() string {
	if v, ok := r[fieldID].(string); ok {
		return v
	}
	return ""
}

func (r Record) SetID(id string) {
	r[fieldID] = id
}

func decodeRecord(data []byte) (Record, error) {
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return r, nil
}

func mergeRecord(base, patch Record) Record {
	merged := make(Record, len(base)+len(patch))
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range patch {
		merged[k] = v
	}
	return merged
}

func matchesFilter(r Record, filter map[string]string) bool {
	for k, want := range filter {
		if !fieldEquals(r[k], want) {
			return false
		}
	}
	return true
}

func fieldEquals(value any, want string) bool {
	switch v := value.(type) {
	case string:
		return v == want
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64) == want
	case bool:
		return strconv.FormatBool(v) == want
	default:
		return false
	}
}
