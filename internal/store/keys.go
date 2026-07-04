package store

import (
	"fmt"
	"strings"
)

func recordKey(collection, id string) string {
	return fmt.Sprintf("col:%s:%s", collection, id)
}

func collectionPrefix(collection string) string {
	return fmt.Sprintf("col:%s:", collection)
}

func namespaced(org, key string) string {
	return org + ":" + key
}

func indexName(org, collection string) string {
	return fmt.Sprintf("%s:col:%s", org, collection)
}

// collectionOf extracts the collection name from a "col:{name}:{id}" key.
// Returns "" for keys that do not match that shape.
func collectionOf(key string) string {
	rest, ok := strings.CutPrefix(key, "col:")
	if !ok {
		return ""
	}
	name, _, ok := strings.Cut(rest, ":")
	if !ok {
		return ""
	}
	return name
}
