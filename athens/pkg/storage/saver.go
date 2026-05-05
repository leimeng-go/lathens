package storage

import (
	"context"
	"io"
)

// Saver saves module metadata and its source to underlying storage.
// Saver 将模块元数据及其源代码保存到底层存储。
type Saver interface {
	Save(ctx context.Context, module, version string, mod []byte, zip io.Reader, info []byte) error
}
