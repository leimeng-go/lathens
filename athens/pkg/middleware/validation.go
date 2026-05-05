package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"athens/pkg/errors"
	"athens/pkg/log"
	"athens/pkg/paths"
)

// NewValidationMiddleware 创建一个验证中间件
// 该中间件会调用外部验证服务来检查模块/版本是否允许访问
// NewValidationMiddleware creates a validation middleware
// that calls an external validation service to check if module/version is allowed.
func NewValidationMiddleware(client *http.Client, validatorHook string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mod, err := paths.GetModule(r)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ctx := r.Context()
			version, _ := paths.GetVersion(r)

			if version != "" {
				response, err := validate(ctx, client, validatorHook, mod, version)
				if err != nil {
					entry := log.EntryFromContext(ctx)
					entry.SystemErr(err)
					w.WriteHeader(http.StatusInternalServerError)
					return
				}

				maybeLogValidationReason(r.Context(), string(response.Message), mod, version)

				if !response.Valid {
					w.WriteHeader(http.StatusForbidden)
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// maybeLogValidationReason 如果有验证消息则记录警告日志
// maybeLogValidationReason logs a warning if there's a validation message.
func maybeLogValidationReason(ctx context.Context, message, mod, version string) {
	if len(message) > 0 {
		entry := log.EntryFromContext(ctx)
		entry.Warnf("error validating %s@%s %s", mod, version, message)
	}
}

// validationParams 验证请求参数
// validationParams represents validation request parameters.
type validationParams struct {
	Module  string `json:"module"`
	Version string `json:"version"`
}

// validationResponse 验证响应结果
// validationResponse represents validation response.
type validationResponse struct {
	Valid   bool
	Message []byte
}

// validate 调用外部验证服务检查模块/版本是否有效
// validate calls external validation service to check if module/version is valid.
func validate(ctx context.Context, client *http.Client, hook, mod, ver string) (validationResponse, error) {
	const op errors.Op = "middleware.validate"

	toVal := &validationParams{Module: mod, Version: ver}
	jsonVal, err := json.Marshal(toVal)
	if err != nil {
		return validationResponse{Valid: false}, errors.E(op, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, hook, bytes.NewReader(jsonVal))
	if err != nil {
		return validationResponse{}, errors.E(op, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return validationResponse{Valid: false}, errors.E(op, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	switch resp.StatusCode {
	case http.StatusOK:
		return validationResponseFromRequest(resp), nil
	case http.StatusForbidden:
		return validationResponseFromRequest(resp), nil
	default:
		return validationResponse{Valid: false}, errors.E(op, "Unexpected status code ", resp.StatusCode)
	}
}

// validationResponseFromRequest 从 HTTP 响应构建验证结果
// validationResponseFromRequest builds validation response from HTTP response.
func validationResponseFromRequest(resp *http.Response) validationResponse {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return validationResponse{Valid: false, Message: []byte("failed to read response body")}
	}
	return validationResponse{Valid: resp.StatusCode == http.StatusOK, Message: body}
}
