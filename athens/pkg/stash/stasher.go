package stash

import (
	"context"
	"time"

	"athens/pkg/errors"
	"athens/pkg/index"
	"athens/pkg/log"
	"athens/pkg/module"
	"athens/pkg/observ"
	"athens/pkg/storage"

	"go.opencensus.io/trace"
	"golang.org/x/sync/singleflight"
)

// Stasher has the job of taking a module
// from an upstream entity and stashing it to a Storage Backend and Index.
// It also returns a string that represents a semver version of
// what was requested, this is helpful if what was requested
// was a descriptive version such as a branch name or a full commit sha.
// Stasher 负责从上游实体获取模块并将其存储到存储后端和索引。
// 它还返回一个表示所请求模块的语义化版本号的字符串，
// 如果请求的是描述性版本（如分支名或完整提交 SHA）这会很有用。
type Stasher interface {
	Stash(ctx context.Context, mod, ver string) (string, error)
}

// Wrapper helps extend the main stasher's functionality with addons.
// Wrapper 帮助使用插件扩展主 stasher 的功能。
type Wrapper func(Stasher) Stasher

// New returns a plain stasher that takes
// a module from a download.Protocol and
// stashes it into a backend.Storage.
// New 返回一个普通的 stasher，它从 download.Protocol 获取模块
// 并将其存储到 backend.Storage 中。
func New(f module.Fetcher, s storage.Backend, indexer index.Indexer, wrappers ...Wrapper) Stasher {
	var st Stasher = &stasher{f, s, storage.WithChecker(s), indexer, &singleflight.Group{}}
	for _, w := range wrappers {
		st = w(st)
	}

	return st
}

// stasher is the main implementation of the Stasher interface.
// stasher 是 Stasher 接口的主要实现。
type stasher struct {
	fetcher module.Fetcher
	storage storage.Backend
	checker storage.Checker
	indexer index.Indexer
	sfg     *singleflight.Group
}

// Stash fetches a module from upstream and stores it in the backend.
// Stash 从上游获取模块并将其存储到后端。
func (s *stasher) Stash(ctx context.Context, mod, ver string) (string, error) {
	const op errors.Op = "stasher.Stash"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	log.EntryFromContext(ctx).Debugf("saving %s@%s to storage...", mod, ver)

	semver_, err, _ := s.sfg.Do(mod+"###"+ver, func() (any, error) {
		// create a new context that ditches whatever deadline the caller passed
		// but keep the tracing info so that we can properly trace the whole thing.
		// 创建一个新的上下文，丢弃调用者传递的任何截止时间，
		// 但保留追踪信息以便我们可以正确追踪整个过程。
		ctx, cancel := context.WithTimeout(trace.NewContext(context.Background(), span), time.Minute*10)
		defer cancel()
		v, err := s.fetchModule(ctx, mod, ver)
		if err != nil {
			return "", errors.E(op, err)
		}
		defer func() { _ = v.Zip.Close() }()
		if v.Semver != ver {
			exists, err := s.checker.Exists(ctx, mod, v.Semver)
			if err != nil {
				return "", errors.E(op, err)
			}
			if exists {
				return v.Semver, nil
			}
		}
		err = s.storage.Save(ctx, mod, v.Semver, v.Mod, v.Zip, v.Info)
		if err != nil {
			return "", errors.E(op, err)
		}
		if s.indexer != nil {
			err = s.indexer.Index(ctx, mod, v.Semver)
			if err != nil && !errors.Is(err, errors.KindAlreadyExists) {
				return "", errors.E(op, err)
			}
		}
		return v.Semver, nil
	})
	if err != nil {
		return "", err
	}

	semver, ok := semver_.(string)
	if !ok {
		return "", errors.E(op, "unexpected type assertion failure for semver", errors.KindUnexpected)
	}
	return semver, nil
}

// fetchModule fetches a module from the upstream using the fetcher.
// fetchModule 使用 fetcher 从上游获取模块。
func (s *stasher) fetchModule(ctx context.Context, mod, ver string) (*storage.Version, error) {
	const op errors.Op = "stasher.fetchModule"
	v, err := s.fetcher.Fetch(ctx, mod, ver)
	if err != nil {
		return nil, errors.E(op, err)
	}
	return v, nil
}
