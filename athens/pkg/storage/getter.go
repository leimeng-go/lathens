package storage

import (
	"context"
	"io"
)

// Getter gets module metadata and its source from underlying storage.
// Getter 从底层存储获取模块元数据及其源代码。
type Getter interface {
	Info(ctx context.Context, module, vsn string) ([]byte, error)
	GoMod(ctx context.Context, module, vsn string) ([]byte, error)
	Zip(ctx context.Context, module, vsn string) (SizeReadCloser, error)
}

// SizeReadCloser extends io.ReadCloser
// with a Size() method that tells you the
// length of the io.ReadCloser if read in full.
// SizeReadCloser 扩展 io.ReadCloser，添加 Size() 方法，
// 用于告知如果完整读取 io.ReadCloser 的长度。
type SizeReadCloser interface {
	io.ReadCloser
	Size() int64
}

// NewSizer is a helper wrapper to return an implementation
// of ReadCloserSizer.
// NewSizer 是一个辅助包装器，用于返回 ReadCloserSizer 的实现。
func NewSizer(rc io.ReadCloser, size int64) SizeReadCloser {
	return &sizeReadCloser{rc, size}
}

type sizeReadCloser struct {
	io.ReadCloser
	size int64
}

func (zf *sizeReadCloser) Size() int64 {
	return zf.size
}
