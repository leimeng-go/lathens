package stash

import (
	"context"
	"time"

	"athens/pkg/config"
	"athens/pkg/errors"
	"athens/pkg/observ"
	"athens/pkg/storage"

	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/client/v3/concurrency"
)

// WithEtcd returns a distributed singleflight
// using an etcd cluster. If it cannot connect,
// to any of the endpoints, it will return an error.
// WithEtcd 返回一个使用 etcd 集群的分布式 singleflight。
// 如果无法连接到任何端点，将返回错误。
func WithEtcd(endpoints []string, checker storage.Checker) (Wrapper, error) {
	c, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, errors.E("stash.WithEtcd", err)
	}
	return func(s Stasher) Stasher {
		return &etcd{client: c, stasher: s, checker: checker}
	}, nil
}

// etcd implements distributed locking using etcd.
// etcd 使用 etcd 实现分布式锁。
type etcd struct {
	client  *clientv3.Client
	stasher Stasher
	checker storage.Checker
}

// Stash acquires an etcd lock before stashing the module.
// Stash 在存储模块之前获取 etcd 锁。
func (s *etcd) Stash(ctx context.Context, mod, ver string) (newVer string, err error) {
	const op errors.Op = "etcd.Stash"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()

	sess, err := concurrency.NewSession(s.client)
	if err != nil {
		return "", errors.E(op, err)
	}
	defer sess.Close()

	m := concurrency.NewMutex(sess, config.FmtModVer(mod, ver))
	if err := m.Lock(ctx); err != nil {
		return "", errors.E(op, err)
	}
	defer m.Unlock(ctx)

	ok, err := s.checker.Exists(ctx, mod, ver)
	if err != nil {
		return "", errors.E(op, err)
	}

	if ok {
		return ver, nil
	}

	newVer, err = s.stasher.Stash(ctx, mod, ver)
	if err != nil {
		return "", errors.E(op, err)
	}
	return newVer, nil
}
