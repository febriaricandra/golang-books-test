package main

import (
	"fmt"
	"net/http"
	"time"
	
	"github.com/go-chi/chi/v5/middleware"
)

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Record start time
		start := time.Now()
		
		// Create a custom response writer to capture status code
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		
		// Call the next handler
		next.ServeHTTP(ww, r)
		
		// Calculate response time
		duration := time.Since(start)
		
		// Log the request details
		fmt.Printf("[%s] %s %s - Status: %d - Response Time: %v\n",
			time.Now().Format("2006-01-02 15:04:05"),
			r.Method,
			r.URL.Path,
			ww.Status(),
			duration,
		)
	})
}