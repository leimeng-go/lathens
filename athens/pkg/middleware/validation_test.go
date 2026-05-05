package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidationParams_JSON(t *testing.T) {
	// 测试 JSON 序列化/反序列化
	// Test JSON serialization/deserialization
	params := validationParams{
		Module:  "github.com/user/repo",
		Version: "v1.0.0",
	}

	data, err := json.Marshal(params)
	require.NoError(t, err, "JSON marshal should not error")

	var unmarshaled validationParams
	err = json.Unmarshal(data, &unmarshaled)
	require.NoError(t, err, "JSON unmarshal should not error")

	assert.Equal(t, params.Module, unmarshaled.Module, "Module mismatch")
	assert.Equal(t, params.Version, unmarshaled.Version, "Version mismatch")
}

func TestValidationResponse(t *testing.T) {
	// 测试验证响应结构
	// Test validation response structure
	resp := validationResponse{
		Valid:   true,
		Message: []byte("test message"),
	}

	assert.True(t, resp.Valid, "Valid should be true")
	assert.Equal(t, "test message", string(resp.Message), "Message mismatch")
}

func TestValidationResponseFromRequest(t *testing.T) {
	// 创建模拟 HTTP 响应
	// Create mock HTTP response
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	require.NoError(t, err, "HTTP request should not error")

	result := validationResponseFromRequest(resp)

	assert.True(t, result.Valid, "Valid should be true for 200 status")
	assert.Equal(t, "success", string(result.Message), "Message mismatch")
}

func TestValidationResponseFromRequest_Forbidden(t *testing.T) {
	// 创建模拟 HTTP 响应（403）
	// Create mock HTTP response (403)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("forbidden"))
	}))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	require.NoError(t, err, "HTTP request should not error")

	result := validationResponseFromRequest(resp)

	assert.False(t, result.Valid, "Valid should be false for 403 status")
	assert.Equal(t, "forbidden", string(result.Message), "Message mismatch")
}

func TestMaybeLogValidationReason(t *testing.T) {
	// 测试空消息不记录日志
	// Test empty message does not log
	ctx := context.Background()
	maybeLogValidationReason(ctx, "", "module", "v1.0.0")
	// 无错误即通过

	// 测试有消息时记录日志
	// Test non-empty message logs
	maybeLogValidationReason(ctx, "some message", "module", "v1.0.0")
	// 无错误即通过（日志输出到标准输出）
}

func TestValidate_Success(t *testing.T) {
	// 创建模拟验证服务
	// Create mock validation service
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求内容类型
		// Verify request content type
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// 解析请求体
		// Parse request body
		var params validationParams
		err := json.NewDecoder(r.Body).Decode(&params)
		require.NoError(t, err, "JSON decode should not error")

		// 返回验证成功
		// Return validation success
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("valid"))
	}))
	defer srv.Close()

	ctx := context.Background()
	client := http.DefaultClient

	result, err := validate(ctx, client, srv.URL, "github.com/user/repo", "v1.0.0")
	require.NoError(t, err, "validate should not error")

	assert.True(t, result.Valid, "Validation should pass")
	assert.Equal(t, "valid", string(result.Message), "Message mismatch")
}

func TestValidate_Forbidden(t *testing.T) {
	// 创建模拟验证服务（返回禁止）
	// Create mock validation service (returns forbidden)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("module not allowed"))
	}))
	defer srv.Close()

	ctx := context.Background()
	client := http.DefaultClient

	result, err := validate(ctx, client, srv.URL, "github.com/user/repo", "v1.0.0")
	require.NoError(t, err, "validate should not error")

	assert.False(t, result.Valid, "Validation should fail")
	assert.Equal(t, "module not allowed", string(result.Message), "Message mismatch")
}

func TestValidate_UnexpectedStatus(t *testing.T) {
	// 创建模拟验证服务（返回意外状态码）
	// Create mock validation service (returns unexpected status)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx := context.Background()
	client := http.DefaultClient

	result, err := validate(ctx, client, srv.URL, "github.com/user/repo", "v1.0.0")

	assert.Error(t, err, "validate should return error for unexpected status")
	assert.False(t, result.Valid, "Validation should fail")
}

func TestNewValidationMiddleware_WithoutChiContext(t *testing.T) {
	// 测试没有 chi 路由上下文时的行为
	// Test behavior without chi router context
	client := http.DefaultClient
	middleware := NewValidationMiddleware(client, "http://validator.example.com")

	called := false
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware(nextHandler)

	w := httptest.NewRecorder()
	r, _ := http.NewRequest(http.MethodGet, "/test", nil)
	handler.ServeHTTP(w, r)

	// 没有模块参数时，请求应该继续传递
	// Without module parameter, request should continue
	assert.True(t, called, "Next handler should be called")
	assert.Equal(t, http.StatusOK, w.Code, "Status code mismatch")
}
