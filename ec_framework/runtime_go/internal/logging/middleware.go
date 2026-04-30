package logging

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// TraceMiddleware extracts a trace ID from the X-Trace-ID request header.
// If the header is absent, a new 16-byte random trace ID is generated.
// The trace ID is stored in the request context so downstream handlers and
// log calls can include it via the ContextAttrs helper.
func TraceMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := r.Header.Get("X-Trace-ID")
		if traceID == "" {
			traceID = generateTraceID()
		}
		ctx := WithTraceID(r.Context(), traceID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// generateTraceID creates a 16-byte hex-encoded random trace ID using
// crypto/rand. No external dependencies are required.
func generateTraceID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
