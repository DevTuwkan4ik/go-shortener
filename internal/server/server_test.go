package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DevTuwkan4ik/go-shortener/internal/store"
)

func newTestServer() *Server {
	return New(store.NewMemoryStore(), "http://localhost:8080")
}

func TestShortenAndRedirect(t *testing.T) {
	srv := newTestServer()

	// Сокращаем ссылку.
	body := strings.NewReader(`{"url":"https://example.com/page"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", body)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("ожидали 201, получили %d", rec.Code)
	}
	var resp shortenResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("не удалось разобрать ответ: %v", err)
	}
	if resp.Code == "" {
		t.Fatal("ожидали непустой код")
	}

	// Переходим по короткой ссылке — должен быть редирект.
	req2 := httptest.NewRequest(http.MethodGet, "/r/"+resp.Code, nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusFound {
		t.Fatalf("ожидали 302, получили %d", rec2.Code)
	}
	if loc := rec2.Header().Get("Location"); loc != "https://example.com/page" {
		t.Fatalf("неверный Location: %q", loc)
	}
}

func TestShortenRejectsInvalidURL(t *testing.T) {
	srv := newTestServer()
	for _, bad := range []string{`{"url":"not a url"}`, `{"url":"ftp://x"}`, `{"url":""}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", strings.NewReader(bad))
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("для %s ожидали 400, получили %d", bad, rec.Code)
		}
	}
}

func TestRedirectMissingReturns404(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/r/nope", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("ожидали 404, получили %d", rec.Code)
	}
}

func TestStatsCountsHits(t *testing.T) {
	srv := newTestServer()

	// Создаём ссылку напрямую через хранилище сервера.
	body := strings.NewReader(`{"url":"https://example.com"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", body)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var resp shortenResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)

	// Дважды переходим.
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest(http.MethodGet, "/r/"+resp.Code, nil)
		srv.ServeHTTP(httptest.NewRecorder(), r)
	}

	// Запрашиваем статистику.
	statReq := httptest.NewRequest(http.MethodGet, "/api/stats/"+resp.Code, nil)
	statRec := httptest.NewRecorder()
	srv.ServeHTTP(statRec, statReq)

	if statRec.Code != http.StatusOK {
		t.Fatalf("ожидали 200, получили %d", statRec.Code)
	}
	var link store.Link
	if err := json.Unmarshal(statRec.Body.Bytes(), &link); err != nil {
		t.Fatalf("не удалось разобрать статистику: %v", err)
	}
	if link.Hits != 2 {
		t.Fatalf("ожидали 2 перехода, получили %d", link.Hits)
	}
}
