package store

import (
	"sync"
	"testing"
)

func TestSaveGeneratesUniqueCodes(t *testing.T) {
	s := NewMemoryStore()
	a := s.Save("https://example.com")
	b := s.Save("https://example.org")

	if a.Code == b.Code {
		t.Fatalf("ожидались разные коды, получили %q дважды", a.Code)
	}
	if s.Count() != 2 {
		t.Fatalf("ожидали Count()=2, получили %d", s.Count())
	}
}

func TestGet(t *testing.T) {
	s := NewMemoryStore()
	saved := s.Save("https://example.com")

	got, ok := s.Get(saved.Code)
	if !ok {
		t.Fatal("ожидали найти ссылку")
	}
	if got.URL != "https://example.com" {
		t.Fatalf("неверный URL: %q", got.URL)
	}

	if _, ok := s.Get("missing"); ok {
		t.Fatal("не ожидали найти несуществующий код")
	}
}

func TestHitIncrements(t *testing.T) {
	s := NewMemoryStore()
	saved := s.Save("https://example.com")

	for i := 1; i <= 3; i++ {
		link, ok := s.Hit(saved.Code)
		if !ok {
			t.Fatal("ожидали успешный Hit")
		}
		if link.Hits != int64(i) {
			t.Fatalf("ожидали Hits=%d, получили %d", i, link.Hits)
		}
	}
}

func TestEncodeBase62(t *testing.T) {
	cases := map[uint64]string{0: "0", 1: "1", 61: "Z", 62: "10"}
	for in, want := range cases {
		if got := encodeBase62(in); got != want {
			t.Errorf("encodeBase62(%d) = %q, ожидали %q", in, got, want)
		}
	}
}

// Проверяем потокобезопасность под -race.
func TestConcurrentSave(t *testing.T) {
	s := NewMemoryStore()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Save("https://example.com")
		}()
	}
	wg.Wait()

	if s.Count() != 100 {
		t.Fatalf("ожидали 100 ссылок, получили %d", s.Count())
	}
}
