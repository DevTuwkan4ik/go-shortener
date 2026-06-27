package store

import (
	"sync"
	"time"
)

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// encodeBase62 кодирует число в компактный код из символов base62.
func encodeBase62(n uint64) string {
	if n == 0 {
		return string(alphabet[0])
	}
	var buf []byte
	for n > 0 {
		buf = append(buf, alphabet[n%62])
		n /= 62
	}
	// Разворачиваем (младшие разряды добавлялись первыми).
	for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
		buf[i], buf[j] = buf[j], buf[i]
	}
	return string(buf)
}

// MemoryStore — потокобезопасное хранилище в памяти.
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]*Link
	seq   uint64
}

// NewMemoryStore создаёт пустое in-memory хранилище.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]*Link)}
}

func (s *MemoryStore) Save(url string) *Link {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	link := &Link{
		Code:      encodeBase62(s.seq),
		URL:       url,
		CreatedAt: time.Now().UTC(),
	}
	s.links[link.Code] = link
	return link
}

func (s *MemoryStore) Get(code string) (*Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.links[code]
	return link, ok
}

func (s *MemoryStore) Hit(code string) (*Link, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, ok := s.links[code]
	if !ok {
		return nil, false
	}
	link.Hits++
	return link, true
}

func (s *MemoryStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.links)
}
