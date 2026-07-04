package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/config"
	"github.com/wellrcosta/bucket-gateway/internal/redis"
	"github.com/wellrcosta/bucket-gateway/internal/store"
)

type memBucket struct {
	data map[string][]byte
}

func (m *memBucket) Set(_ context.Context, _ blip.Target, key string, r json.RawMessage) error {
	m.data[key] = append([]byte(nil), r...)
	return nil
}

func (m *memBucket) Get(_ context.Context, _ blip.Target, key string) (json.RawMessage, error) {
	v, ok := m.data[key]
	if !ok {
		return nil, blip.ErrNotFound
	}
	return v, nil
}

func (m *memBucket) Delete(_ context.Context, _ blip.Target, key string) error {
	delete(m.data, key)
	return nil
}

func (m *memBucket) List(_ context.Context, _ blip.Target, prefix string) ([]string, error) {
	var keys []string
	for k := range m.data {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)
	cache := redis.New(mr.Addr(), "", 0, time.Minute)
	svc := store.NewService(&memBucket{data: map[string][]byte{}}, cache, time.Second)
	cfg := config.Config{BlipHostTemplate: "https://%s.http.msging.net/commands", BlipDefaultOrg: "acme"}
	return NewRouter(NewHandler(svc, cfg))
}

func TestCreateAndGetEndpoint(t *testing.T) {
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodPost, "/collections/users", bytes.NewBufferString(`{"name":"Ana"}`))
	req.Header.Set("Authorization", "Key abc")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status %d", rec.Code)
	}

	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id, _ := created["id"].(string)
	if id == "" {
		t.Fatal("no id returned")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/collections/users/"+id, nil)
	req2.Header.Set("Authorization", "Key abc")
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("get status %d", rec2.Code)
	}
}

func TestMissingAuthReturns401(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/collections/users/1", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
