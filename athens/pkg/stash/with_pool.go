package stash

import (
	"context"

	"athens/pkg/errors"
	"athens/pkg/observ"
)

// withpool implements a worker pool for stash operations.
// withpool 实现了 stash 操作的工作池。
type withpool struct {
	stasher Stasher
	jobCh   chan func()
	done    chan struct{}
}

// WithPool returns a stasher that runs a stash operation
// {numWorkers} at a time.
// WithPool 返回一个 stasher，它一次运行 {numWorkers} 个 stash 操作。
func WithPool(numWorkers int) Wrapper {
	return func(s Stasher) Stasher {
		st := &withpool{
			stasher: s,
			jobCh:   make(chan func()),
			done:    make(chan struct{}),
		}
		st.start(numWorkers)
		return st
	}
}

// start launches the specified number of worker goroutines.
// start 启动指定数量的 worker goroutine。
func (s *withpool) start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		go s.listen()
	}
}

// listen waits for jobs on the channel and executes them.
// listen 在通道上等待作业并执行它们。
func (s *withpool) listen() {
	for f := range s.jobCh {
		f()
	}
	close(s.done)
}

// Close gracefully shuts down the worker pool.
// Close 优雅地关闭工作池。
func (s *withpool) Close() {
	close(s.jobCh)
	<-s.done
}

// Stash queues the stash operation to the worker pool.
// Stash 将 stash 操作排队到工作池。
func (s *withpool) Stash(ctx context.Context, mod, ver string) (string, error) {
	const op errors.Op = "stash.Pool"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	var err error
	var newVer string
	done := make(chan struct{}, 1)
	select {
	case s.jobCh <- func() {
		newVer, err = s.stasher.Stash(ctx, mod, ver)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return "", errors.E(op, ctx.Err())
	}
	if err != nil {
		return "", errors.E(op, err)
	}

	return newVer, nil
}
