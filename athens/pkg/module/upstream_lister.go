package module

import (
	"context"

	"athens/pkg/storage"
)

// UpstreamLister retrieves a list of available module versions from upstream
// i.e. VCS, and a Storage backend.
// UpstreamLister 从上游（即 VCS）和存储后端检索可用模块版本列表。
type UpstreamLister interface {
	List(ctx context.Context, mod string) (*storage.RevInfo, []string, error)
}
