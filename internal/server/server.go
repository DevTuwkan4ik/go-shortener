// Package server содержит HTTP-обработчики сокращателя ссылок.
package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/DevTuwkan4ik/go-shortener/internal/store"
)

// Server связывает хранилище и маршруты HTTP.
type Server struct {
	store   store.Store
	baseURL string
	mux     *http.ServeMux
}

// New создаёт сервер с заданным хранилищем и базовым URL для коротких ссылок.
func New(st store.Store, baseURL string) *Server {
	s := &Server{
		store:   st,
		baseURL: strings.TrimRight(baseURL, "/"),
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

// ServeHTTP делает Server совместимым с http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	// Паттерны с методом и wildcard — возможности ServeMux из Go 1.22+.
	s.mux.HandleFunc("GET /", s.handleIndex)
	s.mux.HandleFunc("POST /api/shorten", s.handleShorten)
	s.mux.HandleFunc("GET /api/stats/{code}", s.handleStats)
	s.mux.HandleFunc("GET /r/{code}", s.handleRedirect)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleIndex(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"service": "go-shortener",
		"links":   s.store.Count(),
		"endpoints": []string{
			"POST /api/shorten",
			"GET /r/{code}",
			"GET /api/stats/{code}",
		},
	})
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Code     string `json:"code"`
	URL      string `json:"url"`
	ShortURL string `json:"short_url"`
}

func (s *Server) handleShorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректный JSON в теле запроса.")
		return
	}

	if !isValidURL(req.URL) {
		writeError(w, http.StatusBadRequest, "Поле 'url' должно быть корректным http(s)-адресом.")
		return
	}

	link := s.store.Save(req.URL)
	writeJSON(w, http.StatusCreated, shortenResponse{
		Code:     link.Code,
		URL:      link.URL,
		ShortURL: s.baseURL + "/r/" + link.Code,
	})
}

func (s *Server) handleRedirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, ok := s.store.Hit(code)
	if !ok {
		writeError(w, http.StatusNotFound, "Короткая ссылка не найдена.")
		return
	}
	http.Redirect(w, r, link.URL, http.StatusFound)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	link, ok := s.store.Get(code)
	if !ok {
		writeError(w, http.StatusNotFound, "Короткая ссылка не найдена.")
		return
	}
	writeJSON(w, http.StatusOK, link)
}

// isValidURL проверяет, что строка — абсолютный http(s)-URL с хостом.
func isValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}
