package download

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"athens/pkg/download/mode"
	"athens/pkg/errors"
	"athens/pkg/log"
	"athens/pkg/module"
	"athens/pkg/observ"
	"athens/pkg/requestid"
	"athens/pkg/stash"
	"athens/pkg/storage"
)

// Protocol is the download protocol which mirrors
// the http requests that cmd/go makes to the proxy.
// Protocol 是下载协议接口，对应 cmd/go 对代理发出的 HTTP 请求。
type Protocol interface {
	// List implements GET /{module}/@v/list
	// List 实现 GET /{module}/@v/list
	List(ctx context.Context, mod string) ([]string, error)

	// Info implements GET /{module}/@v/{version}.info
	// Info 实现 GET /{module}/@v/{version}.info
	Info(ctx context.Context, mod, ver string) ([]byte, error)

	// Latest implements GET /{module}/@latest
	// Latest 实现 GET /{module}/@latest
	Latest(ctx context.Context, mod string) (*storage.RevInfo, error)

	// GoMod implements GET /{module}/@v/{version}.mod
	// GoMod 实现 GET /{module}/@v/{version}.mod
	GoMod(ctx context.Context, mod, ver string) ([]byte, error)

	// Zip implements GET /{module}/@v/{version}.zip
	// Zip 实现 GET /{module}/@v/{version}.zip
	Zip(ctx context.Context, mod, ver string) (storage.SizeReadCloser, error)
}

// Wrapper helps extend the main protocol's functionality with addons.
// Wrapper 用于扩展主协议的功能，通过插件方式添加功能。
type Wrapper func(Protocol) Protocol

// Opts specifies download protocol options to avoid long func signature.
// Opts 指定下载协议选项，避免函数签名过长。
type Opts struct {
	Storage      storage.Backend       // Storage backend. // 存储后端。
	Stasher      stash.Stasher         // Module stasher. // 模块获取器。
	Lister       module.UpstreamLister // Upstream version lister. // 上游版本列表器。
	DownloadFile *mode.DownloadFile    // Download mode configuration. // 下载模式配置。
	NetworkMode  string                // Network mode (strict/offline/fallback). // 网络模式。
}

// NetworkMode constants.
// NetworkMode 网络模式常量。
const (
	Strict   = "strict"   // Strict mode: return error when upstream unavailable. // 严格模式：上游不可用时返回错误。
	Offline  = "offline"  // Offline mode: only use local storage. // 离线模式：只使用本地存储。
	Fallback = "fallback" // Fallback mode: fallback to local storage when upstream unavailable. // 回退模式：上游不可用时使用本地存储。
)

// New returns a full implementation of the download.Protocol
// that the proxy needs. New also takes a variadic list of wrappers
// to extend the protocol's functionality (see addons package).
// The wrappers are applied in order, meaning the last wrapper
// passed is the Protocol that gets hit first.
// New 返回代理所需的 download.Protocol 完整实现。
// New 还接收可变参数包装器列表来扩展协议功能（参见 addons 包）。
// 包装器按顺序应用，意味着最后传入的包装器最先被调用。
func New(opts *Opts, wrappers ...Wrapper) Protocol {
	if opts.DownloadFile == nil {
		opts.DownloadFile = &mode.DownloadFile{Mode: mode.Sync}
	}
	var p Protocol = &protocol{opts.DownloadFile, opts.Storage, opts.Stasher, opts.Lister, opts.NetworkMode}
	for _, w := range wrappers {
		p = w(p)
	}

	return p
}

// protocol is the concrete implementation of the download protocol.
// protocol 是下载协议的具体实现。
type protocol struct {
	df          *mode.DownloadFile
	storage     storage.Backend
	stasher     stash.Stasher
	lister      module.UpstreamLister
	networkMode string
}

func (p *protocol) List(ctx context.Context, mod string) ([]string, error) {
	const op errors.Op = "protocol.List"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()

	var strList, goList []string
	var sErr, goErr error
	var wg sync.WaitGroup

	/*
		TODO: potential refactor:
		TODO: 潜在重构：

		Storage Lister: just return stuff from storage, or error otherwise.
		Storage Lister：只返回存储中的内容，否则返回错误。

		FallbackVCS lister: list from VCS, return empty list if error.
		FallbackVCS lister：从 VCS 列出，出错时返回空列表。

		StrictVCS Lister: list from VCS, error if it doesn't succeed.
		StrictVCS Lister：从 VCS 列出，不成功则返回错误。

		UnionLister(listers ...Lister): combines any number of listers.
		UnionLister(listers ...Lister)：组合任意数量的 lister。
	*/
	wg.Add(1)
	go func() {
		defer wg.Done()
		strList, sErr = p.storage.List(ctx, mod)
	}()

	if p.networkMode != Offline {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, goList, goErr = p.lister.List(ctx, mod)
		}()
	}

	wg.Wait()

	// if we got an unexpected storage err then we can not guarantee that the end result contains all versions
	// a tag or repo could have been deleted
	// 如果遇到意外的存储错误，则无法保证最终结果包含所有版本
	// 可能某个 tag 或仓库被删除了
	if sErr != nil {
		return nil, errors.E(op, sErr)
	}

	// if we're in offline mode, just return what came from storage.
	// 如果是离线模式，直接返回存储中的结果。
	if p.networkMode == Offline {
		return strList, nil
	}

	// if i.e. github is unavailable we should fail as well so that the behavior of the proxy is stable.
	// otherwise we will get different results the next time because i.e. GH is up again
	// 如果 GitHub 等上游不可用，我们也应该失败，以保持代理行为的稳定性
	// 否则下次 GitHub 恢复后会得到不同的结果
	isUnexpGoErr := goErr != nil && !errors.IsRepoNotFoundErr(goErr)
	if isUnexpGoErr && p.networkMode == Strict {
		return nil, errors.E(op, goErr)
	}

	// if we're in fallback mode, and VCS is down, just return what we have in storage,
	// don't remove any pseudo versions.
	// 如果是回退模式，且 VCS 宕机，返回存储中的内容，
	// 不移除任何伪版本。
	if isUnexpGoErr && p.networkMode == Fallback {
		return strList, nil
	}

	isRepoNotFoundErr := goErr != nil && errors.IsRepoNotFoundErr(goErr)
	storageEmpty := len(strList) == 0
	// if storage has no versions, and the repo was deleted/not-found, we know for sure
	// there are no versions that Athens can serve, so just return an error.
	// 如果存储没有版本，且仓库被删除/未找到，
	// 确定 Athens 无法提供任何版本，直接返回错误。
	if isRepoNotFoundErr && storageEmpty {
		return nil, errors.E(op, errors.M(mod), errors.KindNotFound, goErr)
	}

	strListSemVers := removePseudoVersions(strList)
	// if the repo does not exist but athens already saved some versions
	// return those so that running go get github.com/my/mod gives us the newest saved version
	// we should only do that if exclusively pseudo-versions have been saved
	// otherwise @latest would not return the latest stable version but latest commit
	// 如果仓库不存在但 Athens 已保存了一些版本
	// 返回这些版本，让 go get github.com/my/mod 获取最新保存的版本
	// 只有当仅保存了伪版本时才这样做
	// 否则 @latest 不会返回最新稳定版本而是最新提交
	if isRepoNotFoundErr && len(strListSemVers) == 0 {
		return strList, nil
	}
	// if the repo exists we have to filter out pseudo versions to prevent following scenario:
	// user does go get github.com/my/mod
	// there is no sem-ver and so the /list endpoint returns nothing, then /latests gets hit
	// Athens saves the pseudo version x1
	// from now on every time user runs go get github.com/my/mod she/he will get pseudo version x1 even if a newer version x2 exists
	// this is because /list returns non-empty list of versions (x1) and so /latest wont get hit
	// 如果仓库存在，必须过滤掉伪版本以防止以下场景：
	// 用户执行 go get github.com/my/mod
	// 没有 sem-ver，所以 /list 端点不返回任何内容，然后 /latests 被调用
	// Athens 保存伪版本 x1
	// 从现在开始，用户每次执行 go get github.com/my/mod 都会得到伪版本 x1，即使存在更新的版本 x2
	// 这是因为 /list 返回非空版本列表（x1），所以 /latest 不会被调用
	return union(goList, strListSemVers), nil
}

// pseudoVersionRE matches pseudo versions.
// pseudoVersionRE 匹配伪版本的正则表达式。
var pseudoVersionRE = regexp.MustCompile(`^v[0-9]+\.(0\.0-|\d+\.\d+-([^+]*\.)?0\.)\d{14}-[A-Za-z0-9]+(\+incompatible)?$`)

// removePseudoVersions removes pseudo versions from a version list.
// removePseudoVersions 从版本列表中移除伪版本。
func removePseudoVersions(allVersions []string) []string {
	var vers []string
	for _, v := range allVersions {
		// copied from go cmd https://github.com/golang/go/blob/master/src/cmd/go/internal/modfetch/pseudo.go#L93
		// 复制自 go cmd https://github.com/golang/go/blob/master/src/cmd/go/internal/modfetch/pseudo.go#L93
		isPseudoVersion := strings.Count(v, "-") >= 2 && pseudoVersionRE.MatchString(v)
		if !isPseudoVersion {
			vers = append(vers, v)
		}
	}
	return vers
}

func (p *protocol) Latest(ctx context.Context, mod string) (*storage.RevInfo, error) {
	const op errors.Op = "protocol.Latest"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	if p.networkMode == Offline {
		// Go never pings the /@latest endpoint _first_. It always tries /list and if that
		// endpoint returns an empty list then it fallsbacks to calling /@latest.
		// Go 永远不会先请求 /@latest 端点。它总是先尝试 /list，
		// 如果该端点返回空列表，才会回退到调用 /@latest。
		return nil, errors.E(op, "Athens is in offline mode, use /list endpoint", errors.KindNotFound)
	}
	lr, _, err := p.lister.List(ctx, mod)
	if err != nil {
		return nil, errors.E(op, err)
	}

	return lr, nil
}

func (p *protocol) Info(ctx context.Context, mod, ver string) ([]byte, error) {
	const op errors.Op = "protocol.Info"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	info, err := p.storage.Info(ctx, mod, ver)
	if err == nil {
		observ.RecordCacheLookup(ctx, "hit", "info")
	} else if errors.IsNotFoundErr(err) {
		observ.RecordCacheLookup(ctx, "miss", "info")
		err = p.processDownload(ctx, mod, ver, func(newVer string) error {
			info, err = p.storage.Info(ctx, mod, newVer)
			return err
		})
	}
	if err != nil {
		return nil, errors.E(op, err)
	}

	return info, nil
}

func (p *protocol) GoMod(ctx context.Context, mod, ver string) ([]byte, error) {
	const op errors.Op = "protocol.GoMod"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	goMod, err := p.storage.GoMod(ctx, mod, ver)
	if err == nil {
		observ.RecordCacheLookup(ctx, "hit", "gomod")
	} else if errors.IsNotFoundErr(err) {
		observ.RecordCacheLookup(ctx, "miss", "gomod")
		err = p.processDownload(ctx, mod, ver, func(newVer string) error {
			goMod, err = p.storage.GoMod(ctx, mod, newVer)
			return err
		})
	}
	if err != nil {
		return nil, errors.E(op, err)
	}
	return goMod, nil
}

func (p *protocol) Zip(ctx context.Context, mod, ver string) (storage.SizeReadCloser, error) {
	const op errors.Op = "protocol.Zip"
	ctx, span := observ.StartSpan(ctx, op.String())
	defer span.End()
	zip, err := p.storage.Zip(ctx, mod, ver)
	if err == nil {
		observ.RecordCacheLookup(ctx, "hit", "zip")
	} else if errors.IsNotFoundErr(err) {
		observ.RecordCacheLookup(ctx, "miss", "zip")
		err = p.processDownload(ctx, mod, ver, func(newVer string) error {
			zip, err = p.storage.Zip(ctx, mod, newVer)
			return err
		})
	}
	if err != nil {
		return nil, errors.E(op, err)
	}

	return zip, nil
}

// processDownload handles module download based on download mode.
// processDownload 根据下载模式处理模块下载。
func (p *protocol) processDownload(ctx context.Context, mod, ver string, f func(newVer string) error) error {
	const op errors.Op = "protocol.processDownload"
	// Create a new context with custom deadline and ditch whatever deadline was passed by the caller.
	// This is needed so that the async go routines can continue even after the HTTP request is complete (which leads to context cancellation).
	// 创建一个带自定义截止时间的新上下文，忽略调用者传入的截止时间。
	// 这是为了让异步 goroutine 在 HTTP 请求完成后（导致上下文取消）仍能继续执行。
	ctx, cancel := copyContextWithCustomTimeout(ctx, time.Minute*15)
	defer cancel()
	switch p.df.Match(mod) {
	case mode.Sync:
		newVer, err := p.stasher.Stash(ctx, mod, ver)
		if err != nil {
			return errors.E(op, err)
		}
		return f(newVer)
	case mode.Async:
		go func() {
			ctxBg := context.Background()
			ctxBg = requestid.SetInContext(ctxBg, requestid.FromContext(ctx))
			_, _ = p.stasher.Stash(ctxBg, mod, ver)
		}()
		return errors.E(op, "async: module not found", errors.KindNotFound)
	case mode.Redirect:
		return errors.E(op, "redirect", errors.KindRedirect)
	case mode.AsyncRedirect:
		go func() {
			ctxBg := context.Background()
			ctxBg = requestid.SetInContext(ctxBg, requestid.FromContext(ctx))
			_, _ = p.stasher.Stash(ctxBg, mod, ver)
		}()
		return errors.E(op, "async_redirect: module not found", errors.KindRedirect)
	case mode.None:
		return errors.E(op, "none", errors.KindNotFound)
	}
	return nil
}

// union concatenates two version lists and removes duplicates.
// union 合并两个版本列表并移除重复项。
func union(list1, list2 []string) []string {
	if list1 == nil {
		list1 = []string{}
	}
	if list2 == nil {
		list2 = []string{}
	}
	list1 = append(list1, list2...)
	unique := []string{}
	m := make(map[string]struct{})
	for _, v := range list1 {
		if _, ok := m[v]; !ok {
			unique = append(unique, v)
			m[v] = struct{}{}
		}
	}
	return unique
}

// copyContextWithCustomTimeout copies context with custom timeout,
// preserving request_id and log entry.
// copyContextWithCustomTimeout 复制上下文并设置自定义超时时间，
// 保留 request_id 和 log entry。
func copyContextWithCustomTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	ctxCopy, cancel := context.WithTimeout(context.Background(), timeout)
	ctxCopy = requestid.SetInContext(ctxCopy, requestid.FromContext(ctx))
	ctxCopy = log.SetEntryInContext(ctxCopy, log.EntryFromContext(ctx))
	return ctxCopy, cancel
}
