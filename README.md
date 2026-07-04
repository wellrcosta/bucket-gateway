# Bucket Gateway

A small REST service that turns the Blip Bucket into a structured, easy-to-use
store. Any stack (Node, .NET, Go, Blip flows, ...) talks to this gateway over
HTTP instead of dealing with raw Bucket commands.

## Why

The Blip Bucket is a key-value store reached over HTTP (`POST /commands` with
`set` / `get` / `delete`). It has no partial update (`set` rewrites the whole
document), no query, and no concurrency control. Every service ends up handling
the full document by hand.

This gateway adds:

- **Partial updates** — one record per key (`col:{name}:{id}`), so updating a
  field does not rewrite the whole collection.
- **Query** — list a collection and filter by field.
- **No lost updates** — writes are serialized per key with a Redis lock.
- **Low latency** — reads are served from a Redis cache; the Bucket is the
  durable source of truth (write-through).

## The one rule

The gateway is the **single writer** to the Bucket. As long as every write goes
through it, the lock guarantees no lost updates and the cache stays coherent.
If another system writes the same Bucket keys directly, those keys lose the
guarantee and the cache may serve stale data.

## Architecture

```
callers ──HTTP──> gateway ──> Redis  (lock + cache + collection index)
                          └──> Blip Bucket (durable source of truth)
```

Redis is ephemeral (speed + coordination). The Bucket is durable. On a Redis
restart the collection index is rebuilt from the Bucket.

## Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/collections/{name}` | Create a record (generates `id` when absent) |
| GET | `/collections/{name}/{id}` | Read a record |
| PUT | `/collections/{name}/{id}` | Replace a record |
| PATCH | `/collections/{name}/{id}` | Merge fields into a record |
| DELETE | `/collections/{name}/{id}` | Delete a record |
| GET | `/collections/{name}?field=value` | List and filter a collection |
| GET | `/healthz` | Liveness |
| GET | `/metrics` | Prometheus metrics |

Records are schemaless JSON. The gateway does not validate their shape.

### Headers

- `Authorization` — the Blip Key, passed through to the Bucket. Required.
- `X-Organization-Id` — Blip organization; builds
  `https://{org}.http.msging.net/commands`. Optional when `BLIP_DEFAULT_ORG`
  is set.

### Example

```bash
curl -X POST localhost:8080/collections/users \
  -H "Authorization: Key <blip-key>" \
  -H "X-Organization-Id: my-org" \
  -d '{"name":"Ana","email":"ana@x.com"}'

curl localhost:8080/collections/users?email=ana@x.com \
  -H "Authorization: Key <blip-key>" \
  -H "X-Organization-Id: my-org"
```

## Configuration

| Env | Default | Description |
|-----|---------|-------------|
| `PORT` | `8080` | HTTP port |
| `REDIS_ADDR` | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | `` | Redis password |
| `REDIS_DB` | `0` | Redis database |
| `BLIP_HOST_TEMPLATE` | `https://%s.http.msging.net/commands` | Bucket URL template |
| `BLIP_DEFAULT_ORG` | `` | Default organization when the header is absent |
| `CACHE_TTL` | `30s` | Record cache TTL |
| `LOCK_TTL` | `5s` | Per-key write lock TTL |
| `HTTP_TIMEOUT` | `10s` | Blip HTTP client timeout |
| `BLIP_MAX_RETRIES` | `2` | Retries on a Bucket HTTP 429 |
| `BLIP_RETRY_BACKOFF` | `200ms` | Base backoff between 429 retries (honors `Retry-After`) |
| `RATE_LIMIT_RPS` | `20` | Gateway rate limit per org, requests/sec (`0` = off) |
| `RATE_LIMIT_BURST` | `40` | Rate limit burst size |

## Run

Local (needs a Redis running):

```bash
docker run -p 6379:6379 -d redis
go run ./cmd/gateway
```

Full dev stack (gateway + Redis + Prometheus + Loki + Promtail + Grafana), zero
config:

```bash
docker compose -f docker-compose.dev.yml up
```

- Gateway: http://localhost:8080
- Grafana (anonymous admin): http://localhost:3000 — Prometheus + Loki
  datasources already provisioned.

Production (Dokploy) — external Redis, image from GHCR:

```bash
REDIS_ADDR=your-redis:6379 docker compose -f docker-compose.prod.yml up -d
```

Set `REDIS_ADDR` (and `REDIS_PASSWORD` if any) in Dokploy to point at your
Redis. The image is published to `ghcr.io/wellrcosta/bucket-gateway` by CI on
push to `main` and on `v*` tags.

## Test

```bash
go test ./...
```

Tests use an in-memory Redis (`miniredis`) and a fake Bucket, so no network is
required.

## Observability

- **Logs** — structured JSON on stdout (`log/slog`); one line per request with
  method, route, status, duration and org. Scrape with Promtail/Alloy into Loki.
- **Metrics** — Prometheus at `/metrics`: request count/latency, Bucket outcomes,
  Bucket 429s (`gateway_blip_rate_limited_total`), and gateway rejections
  (`gateway_app_rate_limited_total`).

## Rate limiting

- **Bucket 429** — a Bucket rate-limit response is retried with backoff
  (honoring `Retry-After`); if it persists the caller gets **HTTP 429**, not a
  generic 502.
- **Gateway** — on by default (20 rps / burst 40 per org). Tune with
  `RATE_LIMIT_RPS` / `RATE_LIMIT_BURST`; set `RATE_LIMIT_RPS=0` to disable.
  Over-limit callers get **HTTP 429**.

## TLS

The service speaks plain HTTP. Terminate TLS in front of it (for example a
Cloudflare Tunnel or a reverse proxy).
