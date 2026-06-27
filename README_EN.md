<p align="right"><a href="README.md">🇷🇺 Русский</a> · 🇬🇧 <b>English</b></p>

# 🔗 go-shortener

A URL shortener service in **Go** — standard library only (`net/http`), no external
dependencies. Thread-safe in-memory store, race-tested (`-race`), Docker and CI.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![CI](https://github.com/DevTuwkan4ik/go-shortener/actions/workflows/ci.yml/badge.svg)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)

## ✨ Features

- Shorten a URL → a short code (base62 of a counter)
- Redirect via the short link (HTTP 302) with a hit counter
- Per-code stats (hit count, creation date)
- Input URL validation (http/https only)
- **Thread-safe** store (`sync.RWMutex`), a `Store` interface to swap implementations
- Routing via `http.ServeMux` with method and wildcard patterns (Go 1.22+)
- Race-detector tests, multi-stage Docker (final `scratch` image), CI

## 🚀 Run

```bash
git clone https://github.com/DevTuwkan4ik/go-shortener.git
cd go-shortener
go run .              # listens on :8080 (change the port via ADDR)
```

With Docker:

```bash
docker build -t go-shortener .
docker run -p 8080:8080 go-shortener
```

## 📚 API

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/shorten` | Shorten a link: body `{"url":"https://…"}` |
| `GET` | `/r/{code}` | Redirect to the original URL (302) |
| `GET` | `/api/stats/{code}` | Stats for a code |
| `GET` | `/` | Service info |

Example:

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com/DevTuwkan4ik"}'
# { "code":"1", "url":"https://github.com/DevTuwkan4ik", "short_url":"http://localhost:8080/r/1" }

curl -i http://localhost:8080/r/1          # 302 Location: https://github.com/DevTuwkan4ik
curl http://localhost:8080/api/stats/1     # { ..., "hits": 1 }
```

## 🧪 Tests

```bash
go vet ./...
go test -race ./...
```

## 🧱 Structure

```
go-shortener/
├── main.go                     # HTTP server bootstrap
├── go.mod
├── Dockerfile                  # multi-stage → scratch
└── internal/
    ├── store/
    │   ├── store.go            # Store interface and Link model
    │   ├── memory.go           # thread-safe in-memory store
    │   └── memory_test.go
    └── server/
        ├── server.go           # handlers and routes
        └── server_test.go      # httptest
```

## 📝 License

[MIT](LICENSE)
