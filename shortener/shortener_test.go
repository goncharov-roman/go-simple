package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// --- generateCode ---

func TestGenerateCode_Length(t *testing.T) {
	code := generateCode()
	if len(code) != codeLength {
		t.Errorf("len = %d, want %d", len(code), codeLength)
	}
}

func TestGenerateCode_Charset(t *testing.T) {
	code := generateCode()
	for i, r := range code {
		if !strings.ContainsRune(charset, r) {
			t.Errorf("char at %d = %q, not in charset", i, r)
		}
	}
}

// --- Store ---

func TestStore_SaveAndGet(t *testing.T) {
	s := NewStore()
	s.Save("x", "http://x.com")

	url, ok := s.Get("x")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if url != "http://x.com" {
		t.Errorf("got %q, want %q", url, "http://x.com")
	}
}

func TestStore_GetMissing(t *testing.T) {
	s := NewStore()
	_, ok := s.Get("missing")
	if ok {
		t.Fatal("expected ok=false")
	}
}

func TestStore_GetAll(t *testing.T) {
	s := NewStore()
	s.Save("a", "http://a.com")
	s.Save("b", "http://b.com")

	all := s.GetAll()
	if len(all) != 2 {
		t.Fatalf("len = %d, want 2", len(all))
	}
	if all["a"] != "http://a.com" || all["b"] != "http://b.com" {
		t.Errorf("got %v", all)
	}
}

func TestStore_GetAll_ReturnsCopy(t *testing.T) {
	s := NewStore()
	s.Save("a", "http://a.com")

	all := s.GetAll()
	all["b"] = "injected"

	_, exists := s.Get("b")
	if exists {
		t.Fatal("GetAll must return a copy, not a reference")
	}
}

func TestStore_ConcurrentSafe(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Save(generateCode(), "http://example.com")
			s.GetAll()
			s.Get("nonexistent")
		}()
	}
	wg.Wait()
}

// --- Handlers ---

func TestHandleShorten_Success(t *testing.T) {
	s := NewStore()
	h := handleShorten(s, "http://localhost:8080")

	body := `{"url":"https://example.com"}`
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")

	h(w, r)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusCreated)
	}

	var resp shortenResponse
	json.NewDecoder(res.Body).Decode(&resp)

	if resp.Code == "" {
		t.Error("code must not be empty")
	}
	if want := "http://localhost:8080/" + resp.Code; resp.ShortURL != want {
		t.Errorf("ShortURL = %q, want %q", resp.ShortURL, want)
	}

	url, ok := s.Get(resp.Code)
	if !ok {
		t.Fatal("code not persisted in store")
	}
	if url != "https://example.com" {
		t.Errorf("stored url = %q", url)
	}
}

func TestHandleShorten_Errors(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{"invalid JSON", http.MethodPost, `not json`, http.StatusBadRequest},
		{"empty URL", http.MethodPost, `{"url":""}`, http.StatusBadRequest},
		{"missing URL field", http.MethodPost, `{}`, http.StatusBadRequest},
		{"wrong method", http.MethodGet, `{"url":"http://x"}`, http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := handleShorten(NewStore(), "http://localhost:8080")
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tt.method, "/shorten", strings.NewReader(tt.body))
			r.Header.Set("Content-Type", "application/json")

			h(w, r)

			res := w.Result()
			res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestHandleRedirect(t *testing.T) {
	s := NewStore()
	s.Save("abc", "https://example.com")

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantLoc    string
	}{
		{"existing code", "/abc", http.StatusFound, "https://example.com"},
		{"missing code", "/missing", http.StatusNotFound, ""},
		{"empty code", "/", http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := handleRedirect(s)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)

			h(w, r)

			res := w.Result()
			res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
			if tt.wantLoc != "" {
				if got := res.Header.Get("Location"); got != tt.wantLoc {
					t.Errorf("Location = %q, want %q", got, tt.wantLoc)
				}
			}
		})
	}
}

func TestHandleRedirect_WrongMethod(t *testing.T) {
	h := handleRedirect(NewStore())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/abc", nil)

	h(w, r)

	res := w.Result()
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusMethodNotAllowed)
	}
}

func TestHandleListAll(t *testing.T) {
	s := NewStore()
	s.Save("a", "http://a.com")
	s.Save("b", "http://b.com")

	h := handleListAll(s)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/all", nil)

	h(w, r)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var entries []storeEntry
	json.NewDecoder(res.Body).Decode(&entries)

	if len(entries) != 2 {
		t.Fatalf("len = %d, want 2", len(entries))
	}
}

func TestHandleListAll_Empty(t *testing.T) {
	h := handleListAll(NewStore())
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/all", nil)

	h(w, r)

	res := w.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	var entries []storeEntry
	json.NewDecoder(res.Body).Decode(&entries)

	if len(entries) != 0 {
		t.Errorf("len = %d, want 0", len(entries))
	}
}
