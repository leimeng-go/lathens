package storage

import "context"

// Lister is the interface that lists versions of a specific baseURL & module.
// Lister 是列出特定 baseURL 和模块版本的接口。
type Lister interface {
	// List gets all the versions for the given baseURL & module.
	// It returns ErrNotFound if the module isn't found
	// List 获取给定 baseURL 和模块的所有版本。
	// 如果模块未找到，返回 ErrNotFound。
	List(ctx context.Context, module string) ([]string, error)
}
