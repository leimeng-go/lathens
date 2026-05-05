package middleware

import (
	"athens/pkg/log"
	"fmt"
	"net/http"

	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
)

// responseWriter 包装 http.ResponseWriter 以捕获状态码
// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader 实现 http.ResponseWriter 接口
// WriteHeader implements http.ResponseWriter interface
func (rw *responseWriter) WriteHeader(statusCode int) {
	rw.statusCode = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// Flush 实现 http.Flusher 接口，支持 SSE 流式推送
// Flush implements http.Flusher interface for SSE streaming support
func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// RequestLogger 记录 HTTP 请求日志的中间件
// RequestLogger logs incoming HTTP requests
func RequestLogger(h http.Handler) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		rw := &responseWriter{w, 0}
		h.ServeHTTP(rw, r)
		log.EntryFromContext(r.Context()).WithFields(logrus.Fields{
			"http-status": fmtResponseCode(rw.statusCode),
		}).Infof("incoming request")
	}
	return http.HandlerFunc(f)
}

// fmtResponseCode 格式化状态码（带颜色）
// fmtResponseCode formats status code with color
func fmtResponseCode(statusCode int) string {
	if statusCode == 0 {
		statusCode = 200
	}
	status := fmt.Sprint(statusCode)
	switch {
	case statusCode < http.StatusBadRequest:
		status = color.GreenString("%v", status)
	case statusCode >= http.StatusBadRequest && statusCode < http.StatusInternalServerError:
		status = color.HiYellowString("%v", status)
	default:
		status = color.HiRedString("%v", status)
	}
	return status
}
