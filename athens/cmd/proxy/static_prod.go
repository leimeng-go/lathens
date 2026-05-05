//go:build prod
// +build prod

package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
)

//go:embed dist
var staticFS embed.FS

func serveStatic() http.Handler {
	// 生产环境：使用内嵌的静态资源
	staticFiles, err := fs.Sub(staticFS, "dist")
	if err != nil {
		log.Fatal("Failed to load embedded static files:", err)
	}

	fileServer := http.FileServer(http.FS(staticFiles))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// SPA fallback: 如果文件不存在，返回 index.html
		if _, err := staticFiles.Open(r.URL.Path[1:]); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
