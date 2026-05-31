package main

import "sync"

// Store holds the mapping from short codes to long URLs in memory.
// It is safe for concurrent use (multiple HTTP requests hitting it at once).
//
// Java parallel: like a ConcurrentHashMap<String, String> with a
// read-write lock instead of the finer-grained striped locking CHM uses.
type Store struct {
	mu   sync.RWMutex
	urls map[string]string
}

// NewStore creates an empty store.
// Always use this constructor instead of writing Store{} directly,
// because the map needs to be initialized (like new HashMap<>()).
func NewStore() *Store {
	return &Store{
		urls: make(map[string]string),
	}
}

// Save stores a URL under the given code.
// If the code already exists, it's overwritten (no error — same as Map.put).
func (s *Store) Save(code, url string) {
	// Lock() blocks until no other goroutine holds Lock() or RLock().
	// This gives exclusive write access — like a synchronized block in Java.
	s.mu.Lock()
	defer s.mu.Unlock() // defer runs when this function returns — like try/finally
	s.urls[code] = url
}

// Get retrieves a URL by its short code.
// The bool return is Go's idiomatic "optional value" pattern:
//   url, ok := store.Get(code)
//   if !ok { ... not found ... }
//
// Java parallel: Optional<String>, but more explicit.
func (s *Store) Get(code string) (string, bool) {
	// RLock() allows multiple concurrent readers but blocks if a writer holds Lock().
	// Java parallel: ReentrantReadWriteLock.readLock().lock()
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok := s.urls[code]
	return url, ok
}

// GetAll returns a snapshot of all stored entries as a new map.
// The caller gets a copy so it doesn't need to worry about concurrent access.
func (s *Store) GetAll() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Copy the map — same idea as new HashMap<>(original) in Java.
	result := make(map[string]string, len(s.urls))
	for k, v := range s.urls {
		result[k] = v
	}
	return result
}
