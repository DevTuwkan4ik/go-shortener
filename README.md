<p align="right">🇷🇺 <b>Русский</b> · <a href="README_EN.md">🇬🇧 English</a></p>

# 🔗 go-shortener

Сервис сокращения ссылок на **Go** — только стандартная библиотека (`net/http`),
без внешних зависимостей. Потокобезопасное хранилище в памяти, тесты с гонкой
(`-race`), Docker и CI.

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white)
![CI](https://github.com/DevTuwkan4ik/go-shortener/actions/workflows/ci.yml/badge.svg)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)

## ✨ Возможности

- Сокращение URL → короткий код (base62 от счётчика)
- Редирект по короткой ссылке (HTTP 302) со счётчиком переходов
- Статистика по коду (число переходов, дата создания)
- Валидация входного URL (только http/https)
- **Потокобезопасное** хранилище (`sync.RWMutex`), интерфейс `Store` для замены реализации
- Маршрутизация на `http.ServeMux` с паттернами метода и wildcard (Go 1.22+)
- Тесты с детектором гонок, multi-stage Docker (финальный образ `scratch`), CI

## 🚀 Запуск

```bash
git clone https://github.com/DevTuwkan4ik/go-shortener.git
cd go-shortener
go run .              # слушает :8080 (порт меняется через ADDR)
```

Через Docker:

```bash
docker build -t go-shortener .
docker run -p 8080:8080 go-shortener
```

## 📚 API

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/api/shorten` | Сократить ссылку: тело `{"url":"https://…"}` |
| `GET` | `/r/{code}` | Редирект на исходный URL (302) |
| `GET` | `/api/stats/{code}` | Статистика по коду |
| `GET` | `/` | Информация о сервисе |

Пример:

```bash
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://github.com/DevTuwkan4ik"}'
# { "code":"1", "url":"https://github.com/DevTuwkan4ik", "short_url":"http://localhost:8080/r/1" }

curl -i http://localhost:8080/r/1          # 302 Location: https://github.com/DevTuwkan4ik
curl http://localhost:8080/api/stats/1     # { ..., "hits": 1 }
```

## 🧪 Тесты

```bash
go vet ./...
go test -race ./...
```

## 🧱 Структура

```
go-shortener/
├── main.go                     # запуск HTTP-сервера
├── go.mod
├── Dockerfile                  # multi-stage → scratch
└── internal/
    ├── store/
    │   ├── store.go            # интерфейс Store и модель Link
    │   ├── memory.go           # потокобезопасное in-memory хранилище
    │   └── memory_test.go
    └── server/
        ├── server.go           # обработчики и маршруты
        └── server_test.go      # httptest
```

## 📝 Лицензия

[MIT](LICENSE)
