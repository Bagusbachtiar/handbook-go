package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// 1. Logging Middleware: wraps any http.Handler to measure request duration
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Pass the request forward to the next handler in the chain
		next.ServeHTTP(w, r)

		// Runs AFTER the handler finishes!
		log.Printf("[%s] %s took %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// 2. Auth Middleware: blocks requests missing the secret "X-API-Key" header
func apiKeyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != "secret-123" {
			http.Error(w, "Unauthorized: invalid API key", http.StatusUnauthorized)
			return // Stop here! Never calls next.ServeHTTP(w, r)
		}

		// Key is valid -> continue to the actual route handler
		next.ServeHTTP(w, r)
	})
}

// 3. Protected Route Handler
func secretDashboardHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the protected Go dashboard!")
}

func main() {
	mux := http.NewServeMux()

	// Public route (no API key needed)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})

	// Protected route: wrap secretDashboardHandler inside apiKeyMiddleware
	protected := apiKeyMiddleware(http.HandlerFunc(secretDashboardHandler))
	mux.Handle("GET /dashboard", protected)

	// Global middleware: wrap the ENTIRE router inside loggingMiddleware
	serverWithLogs := loggingMiddleware(mux)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", serverWithLogs))
}
