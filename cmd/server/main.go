package main

import (
	"fmt"
	"net/http"
	bucket "token-bucket"
)

// In a real app, you would use a map[string]*bucket.Bucket to track per-IP.
// For this demo, we use a single global bucket for the whole server.
var globalBucket = bucket.NewBucket(5, 1)

// Middleware: This functionality wraps the API
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Check if allowed
		if globalBucket.Allow() {
			// 2. If allowed, pass to the next handler
			next.ServeHTTP(w, r)
		} else {
			// 3. If denied, return 429 Too Many Requests
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		}
	})
}

func main() {
	// A simple handler
	homeHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to the API! You have a token.")
	})

	// Wrap the handler with our rate limiter
	http.Handle("/", RateLimitMiddleware(homeHandler))

	fmt.Println("Server is running on :8080")
	http.ListenAndServe(":8080", nil)
}
