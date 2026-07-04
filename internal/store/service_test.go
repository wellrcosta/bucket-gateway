package store

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/redis"
)

type fakeBucket struct {
	data map[string][]byte
}

func newFakeBucket() *fakeBucket { return &fakeBucket{data: map[string][]byte{}} }

func (f *fakeBucket) Set(_ context.Context, _ blip.Target, key string, resource json.RawMessage) error {
	f.data[key] = append([]byte(nil), resource...)
	return nil
}

func (f *fakeBucket) Get(_ context.Context, _ blip.Target, key string) (json.RawMessage, error) {
	v, ok := f.data[key]
	if !ok {
		return nil, blip.ErrNotFound
	}
	return v, nil
}

func (f *fakeBucket) Delete(_ context.Context, _ blip.Target, key string) error {
	delete(f.data, key)
	return nil
}

func (f *fakeBucket) List(_ context.Context, _ blip.Target, prefix string) ([]string, error) {
	var keys []string
	for k := range f.data {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

func newTestService(t *testing.T) (*Service, *fakeBucket) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)
	cache := redis.New(mr.Addr(), "", 0, time.Minute)
	bucket := newFakeBucket()
	return NewService(bucket, cache, time.Second), bucket
}

func TestCreateGetPatchDeleteFlow(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	sc := Scope{Org: "org"}

	created, err := svc.Create(ctx, sc, "users", Record{"name": "Ana", "email": "ana@x.com"})
	if err != nil {
		t.Fatal(err)
	}
	id := created.ID()
	if id == "" {
		t.Fatal("expected generated id")
	}

	got, err := svc.Get(ctx, sc, "users", id)
	if err != nil {
		t.Fatal(err)
	}
	if got["name"] != "Ana" {
		t.Fatalf("got %v", got)
	}

	patched, err := svc.Patch(ctx, sc, "users", id, Record{"email": "ana@new.com"})
	if err != nil {
		t.Fatal(err)
	}
	if patched["name"] != "Ana" || patched["email"] != "ana@new.com" {
		t.Fatalf("patch lost fields: %v", patched)
	}

	records, err := svc.List(ctx, sc, "users", map[string]string{"email": "ana@new.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1, got %d", len(records))
	}

	if err := svc.Delete(ctx, sc, "users", id); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Get(ctx, sc, "users", id); err == nil {
		t.Fatal("expected not found after delete")
	}
}

func TestListRebuildsIndexFromBucket(t *testing.T) {
	svc, bucket := newTestService(t)
	ctx := context.Background()
	sc := Scope{Org: "org"}
	bucket.data["col:users:1"] = []byte(`{"id":"1","name":"Bob"}`)

	records, err := svc.List(ctx, sc, "users", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0]["name"] != "Bob" {
		t.Fatalf("rebuild failed: %v", records)
	}
}
