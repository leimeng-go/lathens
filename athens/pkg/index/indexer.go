package index

import (
	"context"
	"time"
)

// Line represents a module@version line
// with its metadata such as creation time.
// Line 表示一个 module@version 行及其元数据（如创建时间）。
type Line struct {
	Path, Version string
	Timestamp     time.Time
}

// Indexer is an interface that can process new module@versions
// and also retrieve 'limit' module@versions that were indexed after 'since'.
// Indexer 是一个接口，可以处理新的 module@version 并检索在 'since' 之后索引的 'limit' 个 module@version。
type Indexer interface {
	// Index stores the module@version into the index backend.
	// Implementer must create the Timestamp at the time and set it
	// to the time this method is call.
	// Index 将 module@version 存储到索引后端。
	// 实现者必须在调用此方法时创建时间戳并设置为当前时间。
	Index(ctx context.Context, mod, ver string) error

	// Lines returns the module@version lines given the time and limit
	// constraints
	// Lines 根据时间和限制约束返回 module@version 行。
	Lines(ctx context.Context, since time.Time, limit int) ([]*Line, error)

	// Total returns the total number of module@versions in the index backend.
	// Total 返回索引后端中 module@version 的总数。
	Total(ctx context.Context) (int, error)
}
