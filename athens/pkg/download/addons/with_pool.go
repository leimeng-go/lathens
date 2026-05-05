package addons

import (
	"context"

	"athens/pkg/download"
	"athens/pkg/errors"
	"athens/pkg/storage"
)

// withpool implements a worker pool pattern download protocol wrapper.
// withpool 实现了一个工作池模式的下载协议包装器。
type withpool struct {
	dp    download.Protocol
	jobCh chan func()
	done  chan struct{}
}

// WithPool takes a download Protocol and a number of workers
// and creates a N worker pool that share all the download.Protocol
// methods.
// WithPool 接收下载协议和工作线程数量，
// 创建一个 N 个工作线程共享所有 download.Protocol 方法的池。
func WithPool(workers int) download.Wrapper {
	return func(dp download.Protocol) download.Protocol {
		jobCh := make(chan func())
		p := &withpool{dp: dp, jobCh: jobCh, done: make(chan struct{})}

		p.start(workers)
		return p
	}
}

// start starts the specified number of workers.
// start 启动指定数量的工作线程。
func (p *withpool) start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		go p.listen()
	}
}

// listen listens on the job channel and executes received functions.
// listen 监听作业通道并执行接收到的函数。
func (p *withpool) listen() {
	for f := range p.jobCh {
		f()
	}
	close(p.done)
}

// Close gracefully shuts down the worker pool.
// Close 优雅地关闭工作池。
func (p *withpool) Close() {
	close(p.jobCh)
	<-p.done
}

// List implements GET /{module}/@v/list
// Returns a list of all available versions for a module.
// List 实现 GET /{module}/@v/list
// 返回模块的所有可用版本列表。
func (p *withpool) List(ctx context.Context, mod string) ([]string, error) {
	const op errors.Op = "pool.List"
	var vers []string
	var err error
	done := make(chan struct{}, 1)
	select {
	case p.jobCh <- func() {
		vers, err = p.dp.List(ctx, mod)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return nil, errors.E(op, ctx.Err())
	}
	if err != nil {
		return nil, errors.E(op, err)
	}

	return vers, nil
}

// Info implements GET /{module}/@v/{version}.info
// Returns metadata for a specific module version (JSON format).
// Info 实现 GET /{module}/@v/{version}.info
// 返回指定模块版本的元信息（JSON 格式）。
func (p *withpool) Info(ctx context.Context, mod, ver string) ([]byte, error) {
	const op errors.Op = "pool.Info"
	var info []byte
	var err error
	done := make(chan struct{}, 1)
	select {
	case p.jobCh <- func() {
		info, err = p.dp.Info(ctx, mod, ver)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return nil, errors.E(op, ctx.Err())
	}
	if err != nil {
		return nil, errors.E(op, err)
	}
	return info, nil
}

// Latest implements GET /{module}/@latest
// Returns the latest version information for a module.
// Latest 实现 GET /{module}/@latest
// 返回模块的最新版本信息。
func (p *withpool) Latest(ctx context.Context, mod string) (*storage.RevInfo, error) {
	const op errors.Op = "pool.Latest"
	var info *storage.RevInfo
	var err error
	done := make(chan struct{}, 1)
	select {
	case p.jobCh <- func() {
		info, err = p.dp.Latest(ctx, mod)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return nil, errors.E(op, ctx.Err())
	}
	if err != nil {
		return nil, errors.E(op, err)
	}
	return info, nil
}

// GoMod implements GET /{module}/@v/{version}.mod
// Returns the go.mod file content for a specific module version.
// GoMod 实现 GET /{module}/@v/{version}.mod
// 返回指定模块版本的 go.mod 文件内容。
func (p *withpool) GoMod(ctx context.Context, mod, ver string) ([]byte, error) {
	const op errors.Op = "pool.GoMod"
	var goMod []byte
	var err error
	done := make(chan struct{}, 1)
	select {
	case p.jobCh <- func() {
		goMod, err = p.dp.GoMod(ctx, mod, ver)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return nil, errors.E(op, ctx.Err())
	}
	if err != nil {
		return nil, errors.E(op, err)
	}
	return goMod, nil
}

// Zip implements GET /{module}/@v/{version}.zip
// Returns the zip archive for a specific module version.
// Zip 实现 GET /{module}/@v/{version}.zip
// 返回指定模块版本的 zip 压缩包。
func (p *withpool) Zip(ctx context.Context, mod, ver string) (storage.SizeReadCloser, error) {
	const op errors.Op = "pool.Zip"
	var zip storage.SizeReadCloser
	var err error
	done := make(chan struct{}, 1)
	select {
	case p.jobCh <- func() {
		zip, err = p.dp.Zip(ctx, mod, ver)
		close(done)
	}:
		<-done
	case <-ctx.Done():
		return nil, errors.E(op, ctx.Err())
	}
	if err != nil {
		return nil, errors.E(op, err)
	}
	return zip, nil
}
