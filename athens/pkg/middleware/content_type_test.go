package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContentType(t *testing.T) {
	// 创建中间件处理器
	// Create middleware handler
	handler := ContentType(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/test", nil)
	handler.ServeHTTP(w, r)

	// 验证 Content-Type 响应头
	// Verify Content-Type response header
	assert.Equal(t, http.StatusOK, w.Code, "Status code mismatch")
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"), "Content-Type header mismatch")
}
