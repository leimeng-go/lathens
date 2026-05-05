package storage

import (
	"context"

	"athens/pkg/errors"
)

// Checker is the interface that checks if the version of the module exists.
// Checker 是检查模块版本是否存在的接口。
type Checker interface {
	// Exists checks whether or not module in specified version is present
	// in the backing storage.
	// Exists 检查指定版本的模块是否存在于后端存储中。
	Exists(ctx context.Context, module, version string) (bool, error)
}

// WithChecker wraps the backend with a Checker implementation.
// WithChecker 用 Checker 实现包装后端存储。
func WithChecker(strg Backend) Checker {
	if checker, ok := strg.(Checker); ok {
		return checker
	}
	return &checker{strg}
}

type checker struct {
	strg Backend
}

func (c *checker) Exists(ctx context.Context, module, version string) (bool, error) {
	_, err := c.strg.Info(ctx, module, version)
	if err != nil {
		if errors.Is(err, errors.KindNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
