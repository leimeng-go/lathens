//go:build !prod
// +build !prod

package main

import (
	"net/http"
)

func serveStatic() http.Handler {
	// 开发环境：不处理静态资源，直接返回 204
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}
