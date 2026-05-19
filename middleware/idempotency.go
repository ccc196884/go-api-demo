package middleware

import (
	"bytes"
	"net/http"
	"sync"
)

// cachedResponse holds the status code and body of a previous response.
type cachedResponse struct {
	statusCode int
	body       []byte
	headers    http.Header
}

var idempotencyCache sync.Map

// responseRecorder captures the response for caching.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	buf        bytes.Buffer
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.buf.Write(b)
	return rr.ResponseWriter.Write(b)
}

// Idempotency is an HTTP middleware that deduplicates requests using the
// "Idempotency-Key" request header. Repeated requests with the same key
// receive the cached response without re-executing the handler.
//
// Note: the cache is in-memory and is reset on server restart. For production
// use, replace sync.Map with a persistent store (Redis, PostgreSQL, etc.).
func Idempotency(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			next.ServeHTTP(w, r)
			return
		}

		if cached, ok := idempotencyCache.Load(key); ok {
			cr := cached.(cachedResponse)
			for k, vals := range cr.headers {
				for _, v := range vals {
					w.Header().Add(k, v)
				}
			}
			w.Header().Set("X-Idempotent-Replayed", "true")
			w.WriteHeader(cr.statusCode)
			w.Write(cr.body)
			return
		}

		rr := &responseRecorder{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rr, r)

		idempotencyCache.Store(key, cachedResponse{
			statusCode: rr.statusCode,
			body:       rr.buf.Bytes(),
			headers:    w.Header().Clone(),
		})
	})
}
