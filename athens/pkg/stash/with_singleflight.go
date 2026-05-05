package stash

import (
	"context"
	"sync"

	"athens/pkg/config"
	"athens/pkg/errors"
	"athens/pkg/observ"
)

// WithSingleflight returns a singleflight stasher.
// This two clients make two subsequent
// requests to stash a module, then
// it will only do it once and give the first
// response to both the first and the second client.
// WithSingleflight 返回一个 singleflight stasher。
// 当两个客户端连续请求存储同一个模块时，
// 它只会执行一次，并将第一个响应返回给两个客户端。
func WithSingleflight(s Stasher) Stasher {
	sf := &withsf{}
	sf.stasher = s
	sf.subs = map[string][]chan *sfResp{}

	return sf
}

// sfResp represents the response from a singleflight operation.
// sfResp 表示 singleflight 操作的响应。
type sfResp struct {
	newVer string
	err    error
}

// withsf implements singleflight pattern for stashing modules.
// withsf 实现用于存储模块的 singleflight 模式。
type withsf struct {
	stasher Stasher

	mu   sync.Mutex
	subs map[string][]chan *sfResp
}

// process executes the stash operation and broadcasts the result to all subscribers.
// process 执行 stash 操作并将结果广播给所有订阅者。
func (s *withsf) process(ctx context.Context, mod, ver string) {
	mv := config.FmtModVer(mod, ver)
	newVer, err := s.stasher.Stash(ctx, mod, ver)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ch := range s.subs[mv] {
		ch <- &sfResp{newVer, err}
	}
	delete(s.subs, mv)
}

// Stash implements singleflight pattern - concurrent requests for the same module share the same result.
// Stash 实现 singleflight 模式 - 对同一模块的并发请求共享相同的结果。
func (s *withsf) Stash(ctx context.Context, mod, ver string) (string, error) {
	const op errors.Op = "singleflight.Stash"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()

	mv := config.FmtModVer(mod, ver)
	s.mu.Lock()
	subCh := make(chan *sfResp, 1)
	_, inFlight := s.subs[mv]
	if !inFlight {
		s.subs[mv] = []chan *sfResp{subCh}
		go s.process(ctx, mod, ver)
	} else {
		s.subs[mv] = append(s.subs[mv], subCh)
	}
	s.mu.Unlock()

	resp := <-subCh
	return resp.newVer, resp.err
}
