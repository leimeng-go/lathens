package storage

import "context"

// Deleter deletes module metadata and its source from underlying storage.
// Deleter 从底层存储中删除模块元数据及其源代码。
type Deleter interface {
	// Delete must return ErrNotFound if the module/version are not
	// found.
	// Delete 如果模块/版本未找到，必须返回 ErrNotFound。
	Delete(ctx context.Context, module, vsn string) error
}
