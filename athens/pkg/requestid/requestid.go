package requestid

import "context"

// HeaderKey 是 Athens 用于在日志和出站请求中传递请求 ID 的 HTTP 头键名
const HeaderKey = "Athens-Request-ID"

type key struct{}

// SetInContext 将给定的请求 ID 设置到 context 中
func SetInContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key{}, id)
}

// FromContext 从 context 中获取请求 ID，如果未找到则返回空字符串
func FromContext(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}
