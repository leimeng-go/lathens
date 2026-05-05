package download

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"

	"github.com/gorilla/mux"

	"athens/pkg/download/mode"
	"athens/pkg/errors"
	"athens/pkg/log"
	"athens/pkg/middleware"
	"athens/pkg/stash"
	"athens/pkg/storage"
)

// ProtocolHandler is a function that takes all that it needs to return
// a ready-to-go http handler that serves up cmd/go's download protocol.
// ProtocolHandler 是一个函数类型，接收必要的参数
// 返回一个完整的 HTTP handler 来提供 cmd/go 的下载协议服务。
type ProtocolHandler func(dp Protocol, lggr log.Entry, df *mode.DownloadFile) http.Handler

// HandlerOpts are the generic options for a ProtocolHandler.
// HandlerOpts 是 ProtocolHandler 的通用配置选项。
type HandlerOpts struct {
	Protocol     Protocol           // Protocol implementation. // 下载协议实现。
	Logger       *log.Logger        // Logger instance. // 日志记录器。
	DownloadFile *mode.DownloadFile // Download mode configuration. // 下载模式配置。
	Stasher      stash.Stasher      // Module stasher. // 模块上传/缓存器。
	Saver        storage.Saver      // Module saver for import. // 存储写入器，用于导入。
}

// LogEntryHandler pulls a log entry from the request context. Thanks to the
// LogEntryMiddleware, we should have a log entry stored in the context for each
// request with request-specific fields. This will grab the entry and pass it to
// the protocol handlers.
// LogEntryHandler 从上下文提取日志条目。
// 得益于 LogEntryMiddleware，每个请求的上下文中都存储了
// 带有请求特定字段的日志条目。此函数会获取该条目并传递给协议处理器。
func LogEntryHandler(ph ProtocolHandler, opts *HandlerOpts) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		ent := log.EntryFromContext(r.Context())
		handler := ph(opts.Protocol, ent, opts.DownloadFile)
		handler.ServeHTTP(w, r)
	}
	return http.HandlerFunc(f)
}

// LogEntryImportHandler 从上下文提取日志条目并传入 ImportHandler。
func LogEntryImportHandler(opts *HandlerOpts) http.Handler {
	f := func(w http.ResponseWriter, r *http.Request) {
		ent := log.EntryFromContext(r.Context())
		handler := ImportHandler(opts.Protocol, ent, opts.DownloadFile, opts.Stasher, opts.Saver)
		handler.ServeHTTP(w, r)
	}
	return http.HandlerFunc(f)
}

// RegisterHandlers is a convenience method that registers
// all the download protocol paths for you.
// RegisterHandlers 是一个便捷方法，为你注册所有下载协议路径。
func RegisterHandlers(r *mux.Router, opts *HandlerOpts) {
	// If true, this would only panic at boot time, static nil checks anyone?
	// 如果为 true，这只会在启动时 panic，静态 nil 检查？
	if opts == nil || opts.Protocol == nil || opts.Logger == nil {
		panic("absolutely unacceptable handler opts")
	}
	noCacheMw := middleware.CacheControl("no-cache, no-store, must-revalidate")

	listHandler := LogEntryHandler(ListHandler, opts)
	r.Handle(PathList, noCacheMw(listHandler)).Methods(http.MethodGet)

	latestHandler := LogEntryHandler(LatestHandler, opts)
	r.Handle(PathLatest, noCacheMw(latestHandler)).Methods(http.MethodGet)

	r.Handle(PathVersionInfo, LogEntryHandler(InfoHandler, opts)).Methods(http.MethodGet)
	r.Handle(PathVersionModule, LogEntryHandler(ModuleHandler, opts)).Methods(http.MethodGet)
	r.Handle(PathVersionZip, LogEntryHandler(ZipHandler, opts)).Methods(http.MethodGet)

	// 注册依赖导出路由（同时支持两种路径格式）
	// Register dependency export route (supports both path formats)
	exportHandler := LogEntryHandler(ExportHandler, opts)
	r.Handle("/api/{module:.+}/@v/{version}/export", exportHandler).Methods(http.MethodGet)

	// 注册依赖导入路由
	// Register dependency import route
	importHandler := LogEntryImportHandler(opts)
	r.Handle("/api/import", importHandler).Methods(http.MethodPost)
}

// getRedirectURL builds a redirect URL from base and download path.
// getRedirectURL 构建重定向 URL。
func getRedirectURL(base, downloadPath string) (string, error) {
	url, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	url.Path = path.Join(url.Path, downloadPath)
	return url.String(), nil
}

// ExportHandler 处理依赖导出请求，导出完整模块包（.info + .mod + .zip）
// ExportHandler handles dependency export requests with full module packages.
func ExportHandler(dp Protocol, lggr log.Entry, df *mode.DownloadFile) http.Handler {
	const op errors.Op = "download.ExportHandler"

	f := func(w http.ResponseWriter, r *http.Request) {
		module := mux.Vars(r)["module"]
		version := mux.Vars(r)["version"]

		if module == "" || version == "" {
			http.Error(w, "module and version are required", http.StatusBadRequest)
			return
		}

		// 设置响应头
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s-%s.zip",
			strings.ReplaceAll(module, "/", "-"), version))

		zipWriter := zip.NewWriter(w)
		defer zipWriter.Close()

		// 递归导出所有传递依赖（BFS）
		type modKey struct {
			module  string
			version string
		}
		visited := make(map[modKey]bool)
		var queue []modKey

		queue = append(queue, modKey{module, version})
		visited[modKey{module, version}] = true

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			if err := addModuleToZip(zipWriter, dp, r.Context(), current.module, current.version); err != nil {
				lggr.Warnf("failed to export %s@%s: %v", current.module, current.version, err)
				continue
			}

			modContent, err := dp.GoMod(r.Context(), current.module, current.version)
			if err != nil {
				continue
			}
			curDeps, err := parseGoMod(bytes.NewReader(modContent))
			if err != nil {
				continue
			}

			for _, dep := range curDeps {
				key := modKey{dep.Module, dep.Version}
				if !visited[key] {
					visited[key] = true
					queue = append(queue, key)
				}
			}
		}
	}

	return http.HandlerFunc(f)
}

// Dependency 表示一个依赖
// Dependency represents a Go module dependency.
type Dependency struct {
	Module  string
	Version string
}

// ImportHandler 处理依赖导入请求（上传 zip 包到存储）
// ImportHandler handles dependency import requests (upload zip to storage).
func ImportHandler(dp Protocol, lggr log.Entry, df *mode.DownloadFile, st stash.Stasher, sv storage.Saver) http.Handler {
	const op errors.Op = "download.ImportHandler"

	f := func(w http.ResponseWriter, r *http.Request) {
		if sv == nil {
			lggr.SystemErr(errors.E(op, "saver not configured"))
			http.Error(w, "import not supported", http.StatusNotImplemented)
			return
		}

		// 解析 multipart 表单（限制 100MB）
		if err := r.ParseMultipartForm(100 << 20); err != nil {
			lggr.SystemErr(errors.E(op, err))
			http.Error(w, "failed to parse upload", http.StatusBadRequest)
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "file is required", http.StatusBadRequest)
			return
		}
		defer file.Close()

		zipReader, err := zip.NewReader(file, r.ContentLength)
		if err != nil {
			lggr.SystemErr(errors.E(op, err))
			http.Error(w, "invalid zip file", http.StatusBadRequest)
			return
		}

		// 按 module@version 分组文件，全部读取到内存
		type modGroup struct {
			module  string
			version string
			info    []byte
			mod     []byte
			zip     []byte // .zip 数据
		}
		groups := make(map[string]*modGroup)

		for _, zf := range zipReader.File {
			relPath := strings.TrimPrefix(zf.Name, "dependencies/")
			allParts := strings.Split(relPath, "/")
			if len(allParts) < 3 {
				continue
			}
			// 最后一个部分是文件名 (info/mod/zip)
			// 倒数第二个部分是版本号
			// 前面所有部分拼起来是模块路径
			filename := allParts[len(allParts)-1]
			ver := allParts[len(allParts)-2]
			modName := strings.Join(allParts[:len(allParts)-2], "/")
			if modName == "" || ver == "" || filename == "" {
				continue
			}
			// 只处理已知的文件类型
			if filename != "info" && filename != "mod" && filename != "zip" {
				continue
			}
			key := modName + "@" + ver
			g, ok := groups[key]
			if !ok {
				g = &modGroup{module: modName, version: ver}
				groups[key] = g
			}

			rc, openErr := zf.Open()
			if openErr != nil {
				continue
			}
			data, readErr := io.ReadAll(rc)
			if readErr != nil {
				rc.Close()
				continue
			}
			rc.Close()

			switch filename {
			case "info":
				g.info = data
			case "mod":
				g.mod = data
			case "zip":
				g.zip = data
			}
		}

		// 验证数据完整性
		for _, g := range groups {
			if len(g.info) == 0 || len(g.mod) == 0 || len(g.zip) == 0 {
				lggr.Warnf("module %s@%s missing data: info=%d mod=%d zip=%d",
					g.module, g.version, len(g.info), len(g.mod), len(g.zip))
			}
		}

		type result struct {
			Module  string `json:"module"`
			Version string `json:"version"`
			Status  string `json:"status"`
			Error   string `json:"error,omitempty"`
		}
		var results []result
		var mu sync.Mutex

		var checker interface {
			Info(ctx context.Context, module, vsn string) ([]byte, error)
		}
		if g, ok := sv.(interface {
			Info(ctx context.Context, module, vsn string) ([]byte, error)
		}); ok {
			checker = g
		}

		var wg sync.WaitGroup
		sem := make(chan struct{}, 10)

		for _, g := range groups {
			wg.Add(1)
			go func(m, v string, info, mod, zipData []byte) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				var zipReader io.Reader
				if len(zipData) > 0 {
					zipReader = bytes.NewReader(zipData)
				}

				if zipReader == nil {
					mu.Lock()
					results = append(results, result{Module: m, Version: v, Status: "error", Error: "missing zip data"})
					mu.Unlock()
					return
				}

				// Check if module already exists in storage
				if checker != nil {
					if _, err := checker.Info(r.Context(), m, v); err == nil {
						mu.Lock()
						results = append(results, result{Module: m, Version: v, Status: "skipped"})
						mu.Unlock()
						return
					}
				}

				err := sv.Save(r.Context(), m, v, mod, zipReader, info)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					results = append(results, result{Module: m, Version: v, Status: "error", Error: err.Error()})
					lggr.Warnf("failed to import %s@%s: %v", m, v, err)
					return
				}
				results = append(results, result{Module: m, Version: v, Status: "ok"})
				lggr.Debugf("imported %s@%s", m, v)
			}(g.module, g.version, g.info, g.mod, g.zip)
		}

		wg.Wait()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"total":   len(results),
			"results": results,
		})
	}

	return http.HandlerFunc(f)
}

// parseGoMod 解析 go.mod 文件，提取依赖列表
// parseGoMod parses go.mod file and extracts dependency list.
func parseGoMod(modFile io.Reader) ([]Dependency, error) {
	var deps []Dependency

	data, err := io.ReadAll(modFile)
	if err != nil {
		return nil, err
	}

	scanner := newScanner(data)
	for scanner.scan() {
		line := strings.TrimSpace(scanner.line())

		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		if strings.HasPrefix(line, "require ") {
			parts := strings.Fields(line[8:])
			if len(parts) >= 2 {
				deps = append(deps, Dependency{
					Module:  parts[0],
					Version: parts[1],
				})
			}
		}

		if line == "require (" {
			for scanner.scan() {
				line = strings.TrimSpace(scanner.line())
				if line == ")" {
					break
				}
				if line == "" || strings.HasPrefix(line, "//") {
					continue
				}
				parts := strings.Fields(line)
				if len(parts) >= 2 {
					deps = append(deps, Dependency{
						Module:  parts[0],
						Version: parts[1],
					})
				}
			}
		}
	}

	return deps, nil
}

// simpleScanner 不依赖 bufio.Scanner，避免导入额外包
type simpleScanner struct {
	data    []byte
	pos     int
	cur     string
	hasMore bool
}

func newScanner(data []byte) *simpleScanner {
	s := &simpleScanner{data: data, hasMore: true}
	s.scan()
	return s
}

func (s *simpleScanner) scan() bool {
	if !s.hasMore {
		return false
	}
	idx := bytes.IndexByte(s.data[s.pos:], '\n')
	if idx == -1 {
		s.cur = string(s.data[s.pos:])
		s.hasMore = false
	} else {
		s.cur = string(s.data[s.pos : s.pos+idx])
		s.pos += idx + 1
	}
	return true
}

func (s *simpleScanner) line() string {
	return s.cur
}

// addModuleToZip 下载模块的 .info + .mod + .zip 并添加到导出 zip
// addModuleToZip downloads module's .info + .mod + .zip and adds to export zip.
func addModuleToZip(zw *zip.Writer, dp Protocol, ctx context.Context, module, version string) error {
	info, err := dp.Info(ctx, module, version)
	if err != nil {
		return fmt.Errorf("failed to get info for %s@%s: %w", module, version, err)
	}
	mod, err := dp.GoMod(ctx, module, version)
	if err != nil {
		return fmt.Errorf("failed to get mod for %s@%s: %w", module, version, err)
	}
	zipRC, err := dp.Zip(ctx, module, version)
	if err != nil {
		return fmt.Errorf("failed to get zip for %s@%s: %w", module, version, err)
	}
	zipData, err := io.ReadAll(zipRC)
	zipRC.Close()
	if err != nil {
		return fmt.Errorf("failed to read zip for %s@%s: %w", module, version, err)
	}

	zipPath := path.Join("dependencies", module, version)
	if err := addFileToZip(zw, zipPath, "info", info); err != nil {
		return err
	}
	if err := addFileToZip(zw, zipPath, "mod", mod); err != nil {
		return err
	}
	return addRawZipToZip(zw, zipPath, "zip", bytes.NewReader(zipData))
}

// addFileToZip 将字节数据添加到 zip
// addFileToZip adds byte data to the zip archive.
func addFileToZip(zw *zip.Writer, dir, filename string, content []byte) error {
	zipPath := path.Join(dir, filename)
	header := &zip.FileHeader{
		Name:               zipPath,
		Method:             zip.Store,
		UncompressedSize:   uint32(len(content)),
		UncompressedSize64: uint64(len(content)),
	}
	w, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = w.Write(content)
	return err
}

// addRawZipToZip 将 .zip 文件（可能很大）流式添加到导出 zip
// addRawZipToZip streams a .zip file into the export zip.
func addRawZipToZip(zw *zip.Writer, dir, filename string, src io.Reader) error {
	zipPath := path.Join(dir, filename)
	header := &zip.FileHeader{
		Name:   zipPath,
		Method: zip.Store, // 不压缩，因为它本身已是 zip
	}
	w, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, src)
	return err
}
