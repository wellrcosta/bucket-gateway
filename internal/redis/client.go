package redis

import (
	"context"
	"errors"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

type Client struct {
	rdb *goredis.Client
	ttl time.Duration
}

func New(addr, password string, db int, ttl time.Duration) *Client {
	return &Client{
		rdb: goredis.NewClient(&goredis.Options{Addr: addr, Password: password, DB: db}),
		ttl: ttl,
	}
}

func (c *Client) Ping(ctx context.Context) error {
	return c.rdb.Ping(ctx).Err()
}

func (c *Client) Close() error {
	return c.rdb.Close()
}

func (c *Client) GetRecord(ctx context.Context, key string) ([]byte, error) {
	val, err := c.rdb.Get(ctx, cacheKey(key)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return nil, ErrCacheMiss
	}
	if err != nil {
		return nil, err
	}
	return val, nil
}

func (c *Client) SetRecord(ctx context.Context, key string, value []byte) error {
	return c.rdb.Set(ctx, cacheKey(key), value, c.ttl).Err()
}

func (c *Client) DeleteRecord(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, cacheKey(key)).Err()
}

func (c *Client) IndexAdd(ctx context.Context, index, id string) error {
	return c.rdb.SAdd(ctx, indexKey(index), id).Err()
}

func (c *Client) IndexRemove(ctx context.Context, index, id string) error {
	return c.rdb.SRem(ctx, indexKey(index), id).Err()
}

func (c *Client) IndexMembers(ctx context.Context, index string) ([]string, error) {
	return c.rdb.SMembers(ctx, indexKey(index)).Result()
}

func (c *Client) IndexExists(ctx context.Context, index string) (bool, error) {
	n, err := c.rdb.Exists(ctx, indexKey(index)).Result()
	return n > 0, err
}

func (c *Client) IndexReplace(ctx context.Context, index string, ids []string) error {
	pipe := c.rdb.TxPipeline()
	pipe.Del(ctx, indexKey(index))
	if len(ids) > 0 {
		members := make([]any, len(ids))
		for i, id := range ids {
			members[i] = id
		}
		pipe.SAdd(ctx, indexKey(index), members...)
	}
	_, err := pipe.Exec(ctx)
	return err
}

func cacheKey(k string) string { return "rec:" + k }
func indexKey(k string) string { return "idx:" + k }
func lockKey(k string) string  { return "lock:" + k }
