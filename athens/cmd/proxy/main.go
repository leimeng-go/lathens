package main

import (
	"context"
	"flag"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"athens/cmd/proxy/actions"
	"athens/pkg/config"

	athenslog "athens/pkg/log"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

func main() {
	// 命令行参数解析
	// Command line flag parsing
	var configFile string
	flag.StringVar(&configFile, "config", "", "Path to configuration file (default: athens.toml or env vars)")
	flag.Parse()

	// 加载配置
	// Load configuration
	conf, err := config.Load(configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 设置日志级别
	logLvl, err := logrus.ParseLevel(conf.LogLevel)
	if err != nil {
		stdlog.Fatalf("Could not parse log level %q: %v", conf.LogLevel, err)
	}

	logger := athenslog.New(conf.CloudRuntime, logLvl, conf.LogFormat)

	logrusErrorWriter := logger.WriterLevel(logrus.ErrorLevel)
	defer func() {
		if err := logrusErrorWriter.Close(); err != nil {
			logger.WithError(err).Warn("Could not close logrus writer pipe")
		}
	}()

	stdlog.SetOutput(logrusErrorWriter)
	stdlog.SetFlags(stdlog.Flags())

	r := mux.NewRouter()

	// 初始化后端接口（包括 /api/* 路由）
	// Initialize backend API (includes /api/* routes)
	_, cleanup, err := actions.App(logger, conf, r)
	defer cleanup()
	if err != nil {
		logger.Fatalf("app failed: %s", err.Error())
	}

	// 静态文件服务（根据 build tag 选择：dev=代理前端服务器，prod=内嵌资源）
	// 挂载到 /web 前缀，避免与 /api 路由冲突
	// Static files mounted under /web prefix to avoid conflict with /api routes
	r.PathPrefix("/web").Handler(http.StripPrefix("/web", serveStatic()))
	// 根路径重定向到 /web
	// Redirect root to /web
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/web/", http.StatusMovedPermanently)
	})

	// 注册 pprof 路由（如果配置启用）
	// Register pprof routes (if enabled in config)
	if conf.EnablePprof {
		logger.Infof("Registering pprof debug endpoints")
		pprofRouter := r.PathPrefix("/debug/pprof").Subrouter()
		pprofRouter.HandleFunc("/", pprofIndex)
		pprofRouter.HandleFunc("/cmdline", pprofCmdline)
		pprofRouter.HandleFunc("/profile", pprofProfile)
		pprofRouter.HandleFunc("/symbol", pprofSymbol)
		pprofRouter.HandleFunc("/trace", pprofTrace)
		pprofRouter.PathPrefix("/").HandlerFunc(pprofDefault)
	}

	// 启动服务器（带 graceful shutdown）
	port := conf.Port
	if port == "" {
		port = ":3000"
	}

	// 创建 HTTP server 以支持优雅关闭
	srv := &http.Server{
		Addr:    port,
		Handler: r,
	}

	logger.Info(fmt.Sprintf("Server starting on http://localhost%s", port))

	// 在 goroutine 中启动服务器
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal(fmt.Sprintf("Server failed to start: %v", err))
		}
	}()

	// 等待中断信号以优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server gracefully...")

	// 使用配置的超时时间（如果未配置则使用默认 30s）
	shutdownTimeout := 30 * time.Second
	if conf.ShutdownTimeout > 0 {
		shutdownTimeout = time.Duration(conf.ShutdownTimeout) * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown: %v", err)
		os.Exit(1)
	}

	logger.Info("Server exited gracefully")
}
