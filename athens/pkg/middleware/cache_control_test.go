package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCacheControl(t *testing.T) {
	expected := "private, no-store"
	ch := CacheControl(expected)
	handler := ch(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/test", nil)
	handler.ServeHTTP(w, r)

	// 验证 Cache-Control 响应头
	// Verify Cache-Control response header
	given := w.Result().Header.Get("Cache-Control")
	assert.Equal(t, expected, given, "Cache-Control header mismatch")
}
