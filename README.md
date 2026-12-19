# URL Shortener

A small URL shortener written in Go. Links are stored in Redis Cloud.

## How it works

```
 client ──POST /shorten {"url": ...}──▶ Go app ──SETNX url:<code>──▶ Redis Cloud
 client ◀──201 {"short": ".../abc123"}──┘

 client ──GET /abc123──▶ Go app ──GET url:<code>──▶ Redis Cloud
 client ◀──302 Location: <long url>──┘
```

- `POST /shorten` validates the URL (http/https only), generates a random
  6-character code, and saves it with `SETNX` so an existing code is never
  overwritten.
- `GET /{code}` looks the code up and redirects (302). Unknown code → 404,
  Redis failure → 500.
- `GET /health` returns 200 if Redis answers, otherwise 503.

| File | Role |
|------|------|
| `main.go` | HTTP handlers, config, code generation, URL validation |
| `store.go` | Redis access (`Get`, `Add`, `Ping`) |
| `main_test.go` | Tests for URL validation and code generation |

## Configuration

| Env var | Default | Meaning |
|---------|---------|---------|
| `REDIS_URL` | `redis://localhost:6379` | Redis connection URL. Use `rediss://` for TLS. |
| `PORT` | `8080` | Port the app listens on |
| `BASE_URL` | `http://localhost:<PORT>` | Public address used in returned short links |

Redis Cloud URL format: `redis://default:<password>@<host>:<port>`
(host, port and password are under **Connect** on your database).

For Docker, put the variables in a `.env` file next to `docker-compose.yml`
(it is git-ignored, so the password stays out of the repo):

```
REDIS_URL=redis://default:<password>@<host>:<port>
```

## Run

Without Docker:

    REDIS_URL='redis://default:<password>@<host>:<port>' go run .

With Docker:

    docker compose up --build

## Try it

    curl -X POST localhost:8080/shorten -d '{"url":"https://example.com"}'
    # optional: expire after N seconds (1 to 31536000); expired links return 404
    curl -X POST localhost:8080/shorten -d '{"url":"https://example.com","expires_in":3600}'
    curl -i localhost:8080/<code>
    curl localhost:8080/health

## Test

    go test ./...

## Notes

Redis keeps data in memory. To keep links across Redis restarts, enable data
persistence on your Redis Cloud database.
