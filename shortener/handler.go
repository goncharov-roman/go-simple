package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// --- Request / Response types ---
// In Java: a simple POJO / DTO. In Go: a struct with json tags.
// Tags (backtick-quoted) tell encoding/json what JSON field names to use.

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortURL string `json:"short_url"`
	Code     string `json:"code"`
}

type storeEntry struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

// --- Handlers ---

// handleShorten returns a HandlerFunc that accepts POST /shorten with JSON body {"url": "..."}.
//
// This is a "closure" pattern: the outer function takes dependencies (store, baseURL),
// and returns the actual handler. Java parallel: a Controller constructor injection
// + a @PostMapping method.
func handleShorten(store *Store, baseURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check HTTP method — Go doesn't route by method by default,
		// so we do it manually (like @RequestMapping(method=POST)).
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Read the entire request body.
		// io.ReadAll reads until EOF — like InputStream.readAllBytes() in Java.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}
		// Body must always be closed. net/http docs say to close it even
		// if you don't read it. defer = close in a finally block.
		defer r.Body.Close()

		// Parse JSON — equivalent to ObjectMapper.readValue() in Java.
		var req shortenRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, `Invalid JSON — expecting {"url": "..."}`, http.StatusBadRequest)
			return
		}

		// Validate — url field must not be empty.
		if req.URL == "" {
			http.Error(w, `"url" field is required`, http.StatusBadRequest)
			return
		}

		// Generate a random code and store it.
		code := generateCode()
		store.Save(code, req.URL)

		// Build the response as a struct and encode it to JSON.
		// json.NewEncoder is like ObjectMapper.writeValue() — streaming encoder.
		resp := shortenResponse{
			ShortURL: baseURL + "/" + code,
			Code:     code,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated) // 201 Created — more precise than 200
		json.NewEncoder(w).Encode(resp)
	}
}

// handleRedirect returns a HandlerFunc that looks up a short code and redirects.
//
// This handles GET /{code}. We registered it on "/" (catch-all pattern),
// then manually extract the code from the path.
//
// Java parallel: @GetMapping("/{code}") with @PathVariable.
func handleRedirect(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Extract the code from the URL path by removing the leading "/".
		// e.g. "/abc123" -> "abc123"
		// e.g. "/"      -> ""  (we'll return a 400 for this)
		code := strings.TrimPrefix(r.URL.Path, "/")
		if code == "" {
			http.Error(w, "Missing short code", http.StatusBadRequest)
			return
		}

		// Look up the code in the store.
		// The "ok" variable is Go's comma-ok idiom for map lookups.
		url, ok := store.Get(code)
		if !ok {
			http.Error(w, "Short code not found", http.StatusNotFound)
			return
		}

		// http.Redirect sends a 302 Found response with a Location header.
		// The browser will follow the redirect automatically.
		http.Redirect(w, r, url, http.StatusFound) // 302 Found
	}
}

// handleListAll returns a HandlerFunc that lists every stored entry as JSON.
//
// Java parallel: @GetMapping("/all") returning a List<DTO>.
func handleListAll(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		all := store.GetAll()

		// Convert the map into a slice of entries for cleaner JSON output.
		entries := make([]storeEntry, 0, len(all))
		for code, url := range all {
			entries = append(entries, storeEntry{Code: code, URL: url})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entries)
	}
}
