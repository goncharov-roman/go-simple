package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Create the in-memory store — this is our "database" for now.
	store := NewStore()

	// Read PORT from environment, default to 8080.
	// Same pattern as server.port in Spring Boot.
	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Base URL used in the /shorten response so the client knows
	// where the shortened URL lives.
	baseURL := fmt.Sprintf("http://localhost:%s", port)

	// --- Route registration ---
	// http.HandleFunc registers a handler on the default ServeMux (router).
	//
	// Java parallel: like registering @RequestMapping methods,
	// but instead of annotations, we pass a function to a router.
	//
	// Pattern rules for Go's default mux:
	//   - "/shorten"  (no trailing slash) — exact match only
	//   - "/all"      (no trailing slash) — exact match only
	//   - "/"         (catch-all) — matches any path not matched above

	// POST /shorten — create a short URL
	http.HandleFunc("/shorten", handleShorten(store, baseURL))

	// GET /all — list all stored URLs
	http.HandleFunc("/all", handleListAll(store))

	// GET /{code} — redirect to original URL (catch-all handler)
	http.HandleFunc("/", handleRedirect(store))

	// --- Start the server ---
	// http.ListenAndServe blocks forever (or until the server fails).
	// log.Fatal prints the error and exits with code 1.
	//
	// Java parallel: Tomcat / embedded server startup, but in a single line.
	fmt.Printf("URL shortener running at %s\n", baseURL)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /shorten   Create a short URL  {\"url\": \"...\"}")
	fmt.Println("  GET  /{code}    Redirect to original URL")
	fmt.Println("  GET  /all       List all stored URLs")
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
