package store

import "testing"

func TestKeyNaming(t *testing.T) {
	if got := recordKey("users", "1"); got != "col:users:1" {
		t.Fatalf("recordKey: %s", got)
	}
	if got := collectionPrefix("users"); got != "col:users:" {
		t.Fatalf("collectionPrefix: %s", got)
	}
	if got := indexName("org", "users"); got != "org:col:users" {
		t.Fatalf("indexName: %s", got)
	}
	if got := namespaced("org", "col:users:1"); got != "org:col:users:1" {
		t.Fatalf("namespaced: %s", got)
	}
}
