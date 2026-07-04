package store

import "testing"

func TestMergeRecordKeepsUntouchedFields(t *testing.T) {
	base := Record{"id": "1", "name": "a", "email": "a@x.com"}
	patch := Record{"email": "b@x.com"}
	merged := mergeRecord(base, patch)
	if merged["name"] != "a" {
		t.Fatalf("name lost: %v", merged)
	}
	if merged["email"] != "b@x.com" {
		t.Fatalf("email not updated: %v", merged)
	}
}

func TestMatchesFilter(t *testing.T) {
	r := Record{"email": "a@x.com", "age": float64(30), "active": true}
	if !matchesFilter(r, map[string]string{"email": "a@x.com"}) {
		t.Fatal("string mismatch")
	}
	if !matchesFilter(r, map[string]string{"age": "30"}) {
		t.Fatal("number mismatch")
	}
	if !matchesFilter(r, map[string]string{"active": "true"}) {
		t.Fatal("bool mismatch")
	}
	if matchesFilter(r, map[string]string{"email": "z@x.com"}) {
		t.Fatal("should not match")
	}
}
