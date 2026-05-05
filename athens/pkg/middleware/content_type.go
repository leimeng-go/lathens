package middleware

import (
	"net/http"
)

// ContentType 设置 application/json Content-Type 响应头
// ContentType writes an application/json Content-Type header.
func ContentType(h http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		h.ServeHTTP(w, r)
	}
	return http.HandlerFunc(f)
}
