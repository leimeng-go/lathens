package module

import (
	"context"

	"athens/pkg/storage"
)

// Fetcher fetches module from an upstream source.
// Fetcher 从上游源获取模块。
type Fetcher interface {
	// Fetch downloads the sources from an upstream and returns the corresponding
	// .info, .mod, and .zip files.
	// Fetch 从上游下载源代码并返回相应的 .info、.mod 和 .zip 文件。
	Fetch(ctx context.Context, mod, ver string) (*storage.Version, error)
}
