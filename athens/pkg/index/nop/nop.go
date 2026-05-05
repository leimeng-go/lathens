package nop

import (
	"context"
	"time"

	"athens/pkg/index"
)

// New returns a no-op Indexer.
// New 返回一个空操作的 Indexer。
func New() index.Indexer {
	return indexer{}
}

// indexer is a no-op implementation of index.Indexer.
// indexer 是 index.Indexer 的空操作实现。
type indexer struct{}

func (indexer) Index(ctx context.Context, mod, ver string) error {
	return nil
}

func (indexer) Lines(ctx context.Context, since time.Time, limit int) ([]*index.Line, error) {
	return []*index.Line{}, nil
}

func (indexer) Total(ctx context.Context) (int, error) {
	return 0, nil
}
