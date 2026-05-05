package middleware

import "net/http"

// CacheControl 设置 Cache-Control 响应头
// CacheControl sets Cache-Control response header
func CacheControl(cacheHeaderValue string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", cacheHeaderValue)
			next.ServeHTTP(w, r)
		})
	}
}
