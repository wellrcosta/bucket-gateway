package blip

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wellrcosta/bucket-gateway/internal/metrics"
)

const (
	methodSet      = "set"
	methodGet      = "get"
	methodDelete   = "delete"
	statusFailure  = "failure"
	bucketPrefix   = "/buckets/"
	reasonNotFound = 67
)

var (
	ErrNotFound    = errors.New("bucket resource not found")
	ErrRateLimited = errors.New("bucket rate limit exceeded")
)

type Target struct {
	BaseURL string
	Auth    string
}

type Client struct {
	http       *http.Client
	maxRetries int
	backoff    time.Duration
}

func NewClient(httpClient *http.Client, maxRetries int, backoff time.Duration) *Client {
	return &Client{http: httpClient, maxRetries: maxRetries, backoff: backoff}
}

func (c *Client) Set(ctx context.Context, t Target, key string, resource json.RawMessage) error {
	cmd := command{ID: uuid.NewString(), Method: methodSet, URI: bucketPrefix + key, Type: "application/json", Resource: resource}
	_, err := c.send(ctx, t, cmd)
	return err
}

func (c *Client) Get(ctx context.Context, t Target, key string) (json.RawMessage, error) {
	cmd := command{ID: uuid.NewString(), Method: methodGet, URI: bucketPrefix + key}
	res, err := c.send(ctx, t, cmd)
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, ErrNotFound
	}
	return res, nil
}

func (c *Client) Delete(ctx context.Context, t Target, key string) error {
	cmd := command{ID: uuid.NewString(), Method: methodDelete, URI: bucketPrefix + key}
	_, err := c.send(ctx, t, cmd)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (c *Client) List(ctx context.Context, t Target, prefix string) ([]string, error) {
	cmd := command{ID: uuid.NewString(), Method: methodGet, URI: "/buckets"}
	res, err := c.send(ctx, t, cmd)
	if err != nil {
		return nil, err
	}
	keys, err := parseKeyList(res)
	if err != nil {
		return nil, err
	}
	return appendMatching(nil, keys, prefix), nil
}

func appendMatching(dst, page []string, prefix string) []string {
	for _, k := range page {
		if strings.HasPrefix(k, prefix) {
			dst = append(dst, k)
		}
	}
	return dst
}

func (c *Client) send(ctx context.Context, t Target, cmd command) (json.RawMessage, error) {
	res, err := c.sendWithRetry(ctx, t, cmd)
	metrics.BlipRequests.WithLabelValues(cmd.Method, outcome(err)).Inc()
	return res, err
}

func (c *Client) sendWithRetry(ctx context.Context, t Target, cmd command) (json.RawMessage, error) {
	body, err := json.Marshal(cmd)
	if err != nil {
		return nil, fmt.Errorf("marshal command: %w", err)
	}
	for attempt := 0; ; attempt++ {
		res, retryAfter, err := c.doRequest(ctx, t, body)
		if !errors.Is(err, ErrRateLimited) || attempt >= c.maxRetries {
			return res, err
		}
		if waitErr := sleep(ctx, c.backoffFor(attempt, retryAfter)); waitErr != nil {
			return nil, waitErr
		}
	}
}

func (c *Client) doRequest(ctx context.Context, t Target, body []byte) (json.RawMessage, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.BaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", t.Auth)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("call blip: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		metrics.BlipRateLimited.Inc()
		return nil, retryAfter(resp.Header.Get("Retry-After")), ErrRateLimited
	}
	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("blip http status %d: %s", resp.StatusCode, string(raw))
	}
	res, err := parseEnvelope(raw)
	return res, 0, err
}

func (c *Client) backoffFor(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return retryAfter
	}
	return c.backoff << attempt
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func retryAfter(header string) time.Duration {
	if header == "" {
		return 0
	}
	if secs, err := strconv.Atoi(header); err == nil {
		return time.Duration(secs) * time.Second
	}
	return 0
}

func outcome(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, ErrNotFound):
		return "not_found"
	case errors.Is(err, ErrRateLimited):
		return "rate_limited"
	default:
		return "error"
	}
}

func parseEnvelope(raw []byte) (json.RawMessage, error) {
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("parse envelope: %w", err)
	}
	if env.Status == statusFailure {
		if env.Reason != nil && env.Reason.Code == reasonNotFound {
			return nil, ErrNotFound
		}
		return nil, failureError(env.Reason)
	}
	return env.Resource, nil
}

func failureError(r *reason) error {
	if r == nil {
		return errors.New("blip command failed")
	}
	return fmt.Errorf("blip command failed (code %d): %s", r.Code, r.Description)
}

func parseKeyList(res json.RawMessage) ([]string, error) {
	if len(res) == 0 {
		return nil, nil
	}
	var doc struct {
		Items []string `json:"items"`
	}
	if err := json.Unmarshal(res, &doc); err != nil {
		return nil, fmt.Errorf("parse bucket list: %w", err)
	}
	return doc.Items, nil
}
