package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/redis"
)

var ErrNotFound = errors.New("record not found")

type BucketClient interface {
	Set(ctx context.Context, t blip.Target, key string, resource json.RawMessage) error
	Get(ctx context.Context, t blip.Target, key string) (json.RawMessage, error)
	Delete(ctx context.Context, t blip.Target, key string) error
	List(ctx context.Context, t blip.Target, prefix string) ([]string, error)
}

type Scope struct {
	Org    string
	Target blip.Target
}

type Service struct {
	bucket  BucketClient
	cache   *redis.Client
	lockTTL time.Duration
}

func NewService(bucket BucketClient, cache *redis.Client, lockTTL time.Duration) *Service {
	return &Service{bucket: bucket, cache: cache, lockTTL: lockTTL}
}

func (s *Service) Create(ctx context.Context, sc Scope, collection string, rec Record) (Record, error) {
	if rec == nil {
		rec = Record{}
	}
	id := rec.ID()
	if id == "" {
		id = uuid.NewString()
	}
	rec.SetID(id)
	if err := s.write(ctx, sc, collection, id, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Service) Replace(ctx context.Context, sc Scope, collection, id string, rec Record) (Record, error) {
	if rec == nil {
		rec = Record{}
	}
	rec.SetID(id)
	if err := s.write(ctx, sc, collection, id, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (s *Service) Patch(ctx context.Context, sc Scope, collection, id string, patch Record) (Record, error) {
	lock, err := s.cache.Acquire(ctx, namespaced(sc.Org, recordKey(collection, id)), s.lockTTL)
	if err != nil {
		return nil, err
	}
	defer lock.Release(context.Background())

	current, err := s.read(ctx, sc, collection, id)
	if err != nil {
		return nil, err
	}
	merged := mergeRecord(current, patch)
	merged.SetID(id)
	if err := s.persist(ctx, sc, collection, id, merged); err != nil {
		return nil, err
	}
	return merged, nil
}

func (s *Service) Get(ctx context.Context, sc Scope, collection, id string) (Record, error) {
	return s.read(ctx, sc, collection, id)
}

func (s *Service) Delete(ctx context.Context, sc Scope, collection, id string) error {
	lock, err := s.cache.Acquire(ctx, namespaced(sc.Org, recordKey(collection, id)), s.lockTTL)
	if err != nil {
		return err
	}
	defer lock.Release(context.Background())

	if err := s.bucket.Delete(ctx, sc.Target, recordKey(collection, id)); err != nil {
		return err
	}
	_ = s.cache.DeleteRecord(ctx, namespaced(sc.Org, recordKey(collection, id)))
	_ = s.cache.IndexRemove(ctx, indexName(sc.Org, collection), id)
	return nil
}

func (s *Service) List(ctx context.Context, sc Scope, collection string, filter map[string]string) ([]Record, error) {
	ids, err := s.collectionIDs(ctx, sc, collection)
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(ids))
	for _, id := range ids {
		rec, err := s.read(ctx, sc, collection, id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if matchesFilter(rec, filter) {
			records = append(records, rec)
		}
	}
	return records, nil
}

// Collections lists the distinct collection names present in the Bucket by
// scanning the "col:" key prefix. Sorted, deduplicated.
func (s *Service) Collections(ctx context.Context, sc Scope) ([]string, error) {
	keys, err := s.bucket.List(ctx, sc.Target, "col:")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{})
	names := make([]string, 0)
	for _, k := range keys {
		name := collectionOf(k)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

func (s *Service) write(ctx context.Context, sc Scope, collection, id string, rec Record) error {
	lock, err := s.cache.Acquire(ctx, namespaced(sc.Org, recordKey(collection, id)), s.lockTTL)
	if err != nil {
		return err
	}
	defer lock.Release(context.Background())
	return s.persist(ctx, sc, collection, id, rec)
}

func (s *Service) persist(ctx context.Context, sc Scope, collection, id string, rec Record) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if err := s.bucket.Set(ctx, sc.Target, recordKey(collection, id), data); err != nil {
		return err
	}
	_ = s.cache.SetRecord(ctx, namespaced(sc.Org, recordKey(collection, id)), data)
	_ = s.cache.IndexAdd(ctx, indexName(sc.Org, collection), id)
	return nil
}

func (s *Service) read(ctx context.Context, sc Scope, collection, id string) (Record, error) {
	nsKey := namespaced(sc.Org, recordKey(collection, id))
	if cached, err := s.cache.GetRecord(ctx, nsKey); err == nil {
		return decodeRecord(cached)
	}
	data, err := s.bucket.Get(ctx, sc.Target, recordKey(collection, id))
	if err != nil {
		if errors.Is(err, blip.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	_ = s.cache.SetRecord(ctx, nsKey, data)
	return decodeRecord(data)
}

func (s *Service) collectionIDs(ctx context.Context, sc Scope, collection string) ([]string, error) {
	index := indexName(sc.Org, collection)
	if exists, err := s.cache.IndexExists(ctx, index); err == nil && exists {
		return s.cache.IndexMembers(ctx, index)
	}
	return s.rebuildIndex(ctx, sc, collection, index)
}

func (s *Service) rebuildIndex(ctx context.Context, sc Scope, collection, index string) ([]string, error) {
	keys, err := s.bucket.List(ctx, sc.Target, collectionPrefix(collection))
	if err != nil {
		return nil, err
	}
	prefix := collectionPrefix(collection)
	ids := make([]string, 0, len(keys))
	for _, k := range keys {
		ids = append(ids, strings.TrimPrefix(k, prefix))
	}
	_ = s.cache.IndexReplace(ctx, index, ids)
	return ids, nil
}
