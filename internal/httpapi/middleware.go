package httpapi

import (
	"net/http"
	"strings"
)

func requestID(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("X-Request-ID")); value != "" {
		return value
	}
	return "generated"
}
func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", requestID(r))
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
