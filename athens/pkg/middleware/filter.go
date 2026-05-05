package middleware

import (
	"athens/pkg/module"
	"athens/pkg/paths"
	"net/http"
	"net/url"
	"strings"
)

// NewFilterMiddleware 创建模块过滤中间件
// NewFilterMiddleware creates a module filter middleware
func NewFilterMiddleware(mf *module.Filter, upstreamEndpoint string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mod, err := paths.GetModule(r)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			ver, err := paths.GetVersion(r)
			if err != nil {
				ver = ""
			}
			rule := mf.Rule(mod, ver)
			switch rule {
			case module.Exclude:
				// Exclude: ignore request for this module
				// 排除：忽略此模块的请求
				w.WriteHeader(http.StatusForbidden)
				return
			case module.Include:
				// Include: please handle this module in a usual way
				// 包含：按常规处理此模块
				next.ServeHTTP(w, r)
				return
			case module.Direct:
				// Direct: do not store modules locally, use upstream proxy
				// 直接：不在本地存储模块，使用上游代理
				newURL := redirectToUpstreamURL(upstreamEndpoint, r.URL)
				http.Redirect(w, r, newURL, http.StatusSeeOther)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// redirectToUpstreamURL 构建上游代理 URL
// redirectToUpstreamURL builds upstream proxy URL
func redirectToUpstreamURL(upstreamEndpoint string, u *url.URL) string {
	return strings.TrimSuffix(upstreamEndpoint, "/") + u.Path
}
