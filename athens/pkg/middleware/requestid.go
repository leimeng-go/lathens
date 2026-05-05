package middleware

import (
	"athens/pkg/requestid"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// WithRequestID 为请求生成唯一的 Request ID
// WithRequestID generates a unique request ID for each request
func WithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(requestid.HeaderKey)
		if requestID == "" {
			id := uuid.New().String()
			requestID = strings.ReplaceAll(id, "-", "")
		}
		ctx := requestid.SetInContext(r.Context(), requestID)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
