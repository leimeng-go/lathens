package log

import (
	"context"
)

type ctxKey string

const logEntryKey ctxKey = "log-entry-context-key"

// SetEntryInContext stores an Entry in the request context.
// SetEntryInContext 将 Entry 存储在请求上下文中。
func SetEntryInContext(ctx context.Context, e Entry) context.Context {
	return context.WithValue(ctx, logEntryKey, e)
}

// EntryFromContext returns an Entry that has been stored in the request context.
// If there is no value for the key or the type assertion fails, it returns a new
// entry from the provided logger.
// EntryFromContext 返回存储在请求上下文中的 Entry。
// 如果没有该键的值或类型断言失败，则返回一个 NoOpLogger 的 Entry。
func EntryFromContext(ctx context.Context) Entry {
	e, ok := ctx.Value(logEntryKey).(Entry)
	if !ok || e == nil {
		return NoOpLogger()
	}
	return e
}
