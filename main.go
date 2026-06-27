// Command go-shortener запускает HTTP-сервис сокращения ссылок.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/DevTuwkan4ik/go-shortener/internal/server"
	"github.com/DevTuwkan4ik/go-shortener/internal/store"
)

func main() {
	addr := envOr("ADDR", ":8080")
	baseURL := envOr("BASE_URL", "http://localhost:8080")

	srv := server.New(store.NewMemoryStore(), baseURL)

	log.Printf("go-shortener слушает %s", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
