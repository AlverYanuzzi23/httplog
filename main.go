package main

import (
    "fmt"
    "log"
    "net/http"
    "time"
)

// responseWriter wraps http.ResponseWriter to capture the actual status code
type responseWriter struct {
    http.ResponseWriter
    statusCode int
    wroteHeader bool
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
    return &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
    if !rw.wroteHeader {
        rw.statusCode = code
        rw.wroteHeader = true
        rw.ResponseWriter.WriteHeader(code)
    }
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    if !rw.wroteHeader {
        rw.WriteHeader(http.StatusOK)
    }
    return rw.ResponseWriter.Write(b)
}

// loggingMiddleware logs requests with accurate status codes
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        rw := newResponseWriter(w)
        
        next.ServeHTTP(rw, r)
        
        // Log with actual status code captured by wrapper
        log.Printf("%s %s %d %v",
            r.Method,
            r.URL.Path,
            rw.statusCode,
            time.Since(start),
        )
    })
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
    // Simulate a handler that might write headers before error
    w.Header().Set("Content-Type", "application/json")
    
    if r.URL.Query().Get("error") == "true" {
        w.WriteHeader(http.StatusBadRequest)
        fmt.Fprint(w, `{"error": "bad request"}`)
        return
    }
    
    w.WriteHeader(http.StatusOK)
    fmt.Fprint(w, `{"status": "ok"}`)
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/", helloHandler)
    
    handler := loggingMiddleware(mux)
    
    fmt.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", handler))
}
