// Package store описывает хранилище коротких ссылок.
package store

import "time"

// Link — одна короткая ссылка.
type Link struct {
	Code      string    `json:"code"`
	URL       string    `json:"url"`
	Hits      int64     `json:"hits"`
	CreatedAt time.Time `json:"created_at"`
}

// Store — абстракция хранилища, чтобы реализацию можно было заменить
// (например, in-memory на базу данных) без изменения сервера.
type Store interface {
	// Save сохраняет URL и возвращает созданную ссылку с коротким кодом.
	Save(url string) *Link
	// Get возвращает ссылку по коду.
	Get(code string) (*Link, bool)
	// Hit увеличивает счётчик переходов и возвращает ссылку.
	Hit(code string) (*Link, bool)
	// Count возвращает количество ссылок.
	Count() int
}
