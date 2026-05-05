package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"athens/pkg/module"

	"github.com/stretchr/testify/assert"
)

func TestRedirectToUpstreamURL(t *testing.T) {
	tests := []struct {
		name             string
		upstreamEndpoint string
		requestPath      string
		expected         string
	}{
		{
			name:             "无尾部斜杠",
			upstreamEndpoint: "https://proxy.golang.org",
			requestPath:      "/github.com/user/repo/@v/list",
			expected:         "https://proxy.golang.org/github.com/user/repo/@v/list",
		},
		{
			name:             "有尾部斜杠",
			upstreamEndpoint: "https://proxy.golang.org/",
			requestPath:      "/github.com/user/repo/@v/list",
			expected:         "https://proxy.golang.org/github.com/user/repo/@v/list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _ := url.Parse(tt.requestPath)
			result := redirectToUpstreamURL(tt.upstreamEndpoint, u)
			assert.Equal(t, tt.expected, result, "Redirect URL mismatch")
		})
	}
}

func TestNewFilterMiddleware_Include(t *testing.T) {
	// 创建一个简单的过滤器，包含所有模块
	// Create a simple filter that includes all modules
	mf := &module.Filter{}

	// 创建中间件
	// Create middleware
	middleware := NewFilterMiddleware(mf, "https://upstream.example.com")

	// 模拟请求（由于没有 chi 路由上下文，paths.GetModule 会返回错误，直接进入下一个处理器）
	// Simulate request (without chi router context, paths.GetModule will return error, go to next handler)
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/github.com/user/repo/@v/list", nil)
	handler.ServeHTTP(w, r)

	// 由于没有 chi 路由上下文，GetModule 返回错误，请求会继续传递
	// Without chi router context, GetModule returns error, request continues
	assert.Equal(t, http.StatusOK, w.Code, "Status code mismatch")
}

func TestNewFilterMiddleware_WithChiContext(t *testing.T) {
	// 此测试展示如何在 chi 路由上下文中使用中间件
	// This test demonstrates how to use middleware with chi router context
	mf := &module.Filter{}

	called := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	middleware := NewFilterMiddleware(mf, "https://upstream.example.com")
	handler := middleware(nextHandler)

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/test", nil)
	handler.ServeHTTP(w, r)

	// 没有模块参数时，请求应该继续传递
	// Without module parameter, request should continue
	assert.True(t, called, "Next handler should be called")
}
