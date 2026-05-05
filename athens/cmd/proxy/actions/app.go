package actions

import (
	"athens/pkg/config"
	"athens/pkg/download"
	"athens/pkg/download/addons"
	"athens/pkg/download/mode"
	"athens/pkg/index"
	indexmem "athens/pkg/index/mem"
	indexmysql "athens/pkg/index/mysql"
	indexpg "athens/pkg/index/postgres"
	"athens/pkg/log"
	"athens/pkg/middleware"
	"athens/pkg/module"
	"athens/pkg/observ"
	"athens/pkg/stash"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/spf13/afero"
)

// App 创建 API 路由
// App sets up all the application routes
func App(l *log.Logger, c *config.Config, r *mux.Router) (*mux.Router, func(), error) {
	var cleanups []func()
	cleanup := func() {
		for _, fn := range cleanups {
			fn()
		}
	}

	// 添加日志 Hook，复制日志到缓冲区（不影响控制台输出）
	// Add log hook to copy logs to buffer (doesn't affect console output)
	logHook := &LogrusHook{buffer: globalLogBuffer}
	l.AddHook(logHook)

	// 中间件
	// Middleware
	r.Use(middleware.WithRequestID)
	r.Use(middleware.LogEntryMiddleware(l))
	r.Use(middleware.ContentType)

	// 验证中间件（如果配置了 ValidatorHook）
	// Validation middleware (if ValidatorHook is configured)
	if c.ValidatorHook != "" {
		l.Infof("Enabling validation middleware with hook: %s", c.ValidatorHook)
		validationClient := &http.Client{Timeout: time.Duration(c.Timeout) * time.Second}
		r.Use(middleware.NewValidationMiddleware(validationClient, c.ValidatorHook))
	}

	// 健康检查
	// Health check
	r.HandleFunc("/api/healthz", healthHandler).Methods(http.MethodGet)
	// 管理后台路由
	// Admin dashboard routes
	r.HandleFunc("/api/version", versionHandler).Methods(http.MethodGet)
	r.HandleFunc("/api/system/stream", systemStreamHandler).Methods(http.MethodGet)
	r.HandleFunc("/api/logs/stream", logStreamHandler).Methods(http.MethodGet)
	r.HandleFunc("/api/robots.txt", robotsHandler(c)).Methods(http.MethodGet)

	// 初始化 storage backend
	// Initialize storage backend
	s, err := GetStorage(c.StorageType, c.Storage, time.Duration(c.Timeout)*time.Second)
	if err != nil {
		return nil, cleanup, fmt.Errorf("failed to initialize storage: %w", err)
	}
	l.Infof("Using storage type: %s", c.StorageType)

	// 就绪探针（需要 storage）
	// Readiness probe (requires storage)
	r.HandleFunc("/api/readyz", getReadinessHandler(s)).Methods(http.MethodGet)

	// 注册 catalog 路由（需要 storage）
	// Register catalog route (requires storage)
	r.Handle("/api/catalog", catalogHandler(s)).Methods(http.MethodGet)

	// 注册指标导出器
	// Register stats exporter
	if c.StatsExporter != "" {
		_, err := observ.RegisterStatsExporter(r, c.StatsExporter, "athens")
		if err != nil {
			l.WithError(err).Warn("Failed to register stats exporter")
		}
	}

	// 注册追踪导出器
	// Register trace exporter
	if c.TraceExporter != "" {
		flush, err := observ.RegisterExporter(c.TraceExporter, c.TraceExporterURL, "athens", c.GoEnv)
		if err != nil {
			l.WithError(err).Warn("Failed to register trace exporter")
		} else {
			cleanups = append(cleanups, flush)
			l.Infof("Trace exporter registered: %s at %s", c.TraceExporter, c.TraceExporterURL)
			l.Infof("Trace exporter ping: %s", observ.SendTestSpan())
		}
	} else {
		l.Warn("No trace exporter configured, spans will not be exported")
	}

	// 初始化索引器
	// Initialize indexer
	indexer, err := getIndex(c)
	if err != nil {
		return nil, cleanup, err
	}
	r.HandleFunc("/api/index", IndexHandler(indexer)).Methods(http.MethodGet)

	// Download Protocol:
	// the download.Protocol and the stash.Stasher interfaces are composable
	// in a middleware fashion.
	// 下载协议：download.Protocol 和 stash.Stasher 接口可以中间件方式组合。
	fs := afero.NewOsFs()
	fetcher, err := module.NewGoGetFetcher(c.GoBinary, c.GoGetDir, c.GoBinaryEnvVars, fs)
	if err != nil {
		return nil, cleanup, err
	}

	lister := module.NewVCSLister(c.GoBinary, c.GoBinaryEnvVars, fs, time.Duration(c.Timeout)*time.Second)

	st := stash.New(fetcher, s, indexer)

	df, err := mode.NewFile(c.DownloadMode, c.DownloadURL)
	if err != nil {
		return nil, cleanup, err
	}

	dpOpts := &download.Opts{
		Storage:      s,
		Stasher:      st,
		Lister:       lister,
		DownloadFile: df,
		NetworkMode:  c.NetworkMode,
	}

	dp := download.New(dpOpts, addons.WithPool(c.ProtocolWorkers))
	handlerOpts := &download.HandlerOpts{Protocol: dp, Logger: l, DownloadFile: df, Stasher: st, Saver: s}
	download.RegisterHandlers(r, handlerOpts)

	// 打印所有注册的 API 路由
	// Print all registered API routes
	printRoutes(r)

	return r, cleanup, nil
}

// getIndex 获取索引器
// getIndex returns the indexer based on configuration
func getIndex(c *config.Config) (index.Indexer, error) {
	// 根据 IndexType 创建不同的索引器
	// Create different indexers based on c.IndexType
	switch c.IndexType {
	case "", "none":
		// 无索引器
		// No indexer
		return nil, nil
	case "memory":
		return indexmem.New(), nil
	case "mysql":
		return indexmysql.New(c.Index.MySQL)
	case "postgres":
		return indexpg.New(c.Index.Postgres)
	default:
		return nil, fmt.Errorf("unknown index type: %s", c.IndexType)
	}
}

// printRoutes 打印所有注册的路由
// printRoutes prints all registered routes
func printRoutes(r *mux.Router) {
	fmt.Println("Registered routes:")
	r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		fmt.Printf("  %-40s %s\n", path, methods)
		return nil
	})
}
