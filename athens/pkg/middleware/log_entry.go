package middleware

import (
	"athens/pkg/log"
	"fmt"
	"net/http"
	"time"

	"athens/pkg/requestid"
	"github.com/sirupsen/logrus"
)

// LogEntryMiddleware 记录 HTTP 请求日志的中间件
// LogEntryMiddleware logs HTTP request information
func LogEntryMiddleware(lggr *log.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ctx := r.Context()

			// 包装 ResponseWriter 以捕获状态码
			// Wrap ResponseWriter to capture status code
			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			ent := lggr.WithFields(logrus.Fields{
				"http-method": r.Method,
				"http-path":   r.URL.Path,
				"request-id":  requestid.FromContext(ctx),
			})
			ctx = log.SetEntryInContext(ctx, ent)

			// 继续处理下一个 handler
			// Continue to next handler
			next.ServeHTTP(rw, r.WithContext(ctx))

			// 请求处理完成后记录日志
			// Log after request is processed
			duration := time.Since(start)
			ent.WithFields(map[string]any{
				"status":   fmt.Sprintf("%d", rw.statusCode),
				"duration": duration,
			}).Infof("HTTP request")
		})
	}
}
