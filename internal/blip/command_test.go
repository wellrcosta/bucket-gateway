package blip

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseEnvelopeSuccess(t *testing.T) {
	raw := []byte(`{"status":"success","resource":{"id":"1","name":"x"}}`)
	res, err := parseEnvelope(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(res, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["name"] != "x" {
		t.Fatalf("got %v", doc)
	}
}

func TestParseEnvelopeNotFound(t *testing.T) {
	raw := []byte(`{"status":"failure","reason":{"code":67,"description":"not found"}}`)
	if _, err := parseEnvelope(raw); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestParseEnvelopeFailure(t *testing.T) {
	raw := []byte(`{"status":"failure","reason":{"code":42,"description":"boom"}}`)
	_, err := parseEnvelope(raw)
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("expected generic failure, got %v", err)
	}
}

func TestParseKeyList(t *testing.T) {
	raw := []byte(`{"total":2,"items":["col:users:1","col:users:2"]}`)
	keys, err := parseKeyList(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 2 {
		t.Fatalf("got %v", keys)
	}
}
