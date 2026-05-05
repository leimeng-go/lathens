package actions

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"

	"athens/pkg/build"
)

// SystemStatus 表示系统状态信息
type SystemStatus struct {
	Status        string  `json:"status"`
	Uptime        string  `json:"uptime"`
	UptimeSeconds float64 `json:"uptimeSeconds"`
	Version       string  `json:"version"`
	GoVersion     string  `json:"goVersion"`
	OSArch        string  `json:"osArch"`
	MemoryUsage   string  `json:"memoryUsage"`
	MemoryPercent float64 `json:"memoryPercent"`
	GoRoutines    int     `json:"goRoutines"`
	CPUUsage      float64 `json:"cpuUsage"`
}

// 系统启动时间
var startTime = time.Now()

// CPU 使用率计算相关变量
var (
	lastCPUUsage  float64
	lastMemStats  runtime.MemStats
	lastCheckTime time.Time
	cpuMutex      sync.Mutex
)

// systemStatusHandler 处理系统状态API请求（实时数据）
// systemStatusHandler handles system status API request (real-time data)
func systemStatusHandler(w http.ResponseWriter, r *http.Request) {
	// 获取系统状态信息（每次都实时获取）
	status := getSystemStatus()

	// 设置响应头
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Expires", "0")

	// 返回JSON响应
	if err := json.NewEncoder(w).Encode(status); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

// systemStreamHandler 处理系统状态流式推送（SSE）
// systemStreamHandler handles system status streaming via Server-Sent Events
func systemStreamHandler(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// 设置 SSE 响应头
	// Set SSE response headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 推送间隔，默认 2 秒，可通过 ?interval=5 自定义
	// Push interval, default 2s, customizable via ?interval=5
	interval := 2 * time.Second
	if iv := r.URL.Query().Get("interval"); iv != "" {
		if seconds, err := time.ParseDuration(iv + "s"); err == nil && seconds >= 1*time.Second {
			interval = seconds
		}
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 立即推送一次
	// Push immediately
	status := getSystemStatus()
	if data, err := json.Marshal(status); err == nil {
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}

	// 定时推送系统状态
	// Periodically push system status
	for {
		select {
		case <-r.Context().Done():
			// 客户端断开连接
			// Client disconnected
			return
		case <-ticker.C:
			status := getSystemStatus()
			data, err := json.Marshal(status)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

// getSystemStatus 获取系统状态信息（实时）
func getSystemStatus() *SystemStatus {
	// 计算运行时间（实时）
	uptime := time.Since(startTime)
	uptimeStr := formatUptime(uptime)
	uptimeSeconds := uptime.Seconds()

	// 获取内存使用情况（实时）
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	memoryUsage := formatMemory(memStats.Alloc)

	// 估算内存使用百分比
	memoryPercent := 0.0
	if memStats.Sys > 0 {
		memoryPercent = float64(memStats.Alloc) / float64(memStats.Sys) * 100
	}

	// 获取版本信息
	buildInfo := build.Data()

	// 获取 Goroutine 数量（实时）
	numGoroutines := runtime.NumGoroutine()

	// 获取系统架构
	osArch := fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)

	// 计算实时 CPU 使用率
	cpuUsage := calculateCPUUsage()

	// 创建系统状态对象
	return &SystemStatus{
		Status:        "healthy",
		Uptime:        uptimeStr,
		UptimeSeconds: uptimeSeconds,
		Version:       buildInfo.Version,
		GoVersion:     runtime.Version(),
		OSArch:        osArch,
		MemoryUsage:   memoryUsage,
		MemoryPercent: memoryPercent,
		GoRoutines:    numGoroutines,
		CPUUsage:      cpuUsage,
	}
}

// calculateCPUUsage 计算 CPU 使用率
// 通过两次采样之间的 GC 暂停时间和堆分配速率来估算
func calculateCPUUsage() float64 {
	cpuMutex.Lock()
	defer cpuMutex.Unlock()

	now := time.Now()

	// 首次调用，初始化基准值
	if lastCheckTime.IsZero() {
		runtime.ReadMemStats(&lastMemStats)
		lastCheckTime = now
		return 0.0
	}

	// 计算时间间隔
	elapsed := now.Sub(lastCheckTime).Seconds()
	if elapsed < 0.1 {
		// 间隔太短，返回上次结果
		return lastCPUUsage
	}

	// 获取当前的内存统计
	var currentMemStats runtime.MemStats
	runtime.ReadMemStats(&currentMemStats)

	// 通过 GC 暂停时间和堆分配速率来估算 CPU 使用率
	gcPauseDelta := float64(currentMemStats.PauseTotalNs - lastMemStats.PauseTotalNs)
	heapAllocDelta := float64(currentMemStats.TotalAlloc - lastMemStats.TotalAlloc)

	// GC 暂停时间占比（纳秒转秒）
	gcPausePercent := (gcPauseDelta / 1e9) / elapsed * 100

	// 堆分配速率（MB/s）
	heapAllocRate := heapAllocDelta / 1e6 / elapsed

	// 简化的 CPU 使用率估算
	cpuUsage := gcPausePercent + (heapAllocRate * 0.1)

	// 限制在合理范围内（0-100）
	if cpuUsage < 0 {
		cpuUsage = 0
	}
	if cpuUsage > 100 {
		cpuUsage = 100
	}

	// 更新基准值
	lastMemStats = currentMemStats
	lastCheckTime = now
	lastCPUUsage = cpuUsage

	return cpuUsage
}

// formatUptime 格式化运行时间
func formatUptime(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	}
	return fmt.Sprintf("%dm %ds", minutes, seconds)
}

// formatMemory 格式化内存大小
func formatMemory(bytes uint64) string {
	const (
		KB = 1024
		MB = 1024 * KB
		GB = 1024 * MB
	)

	var value float64
	var unit string

	switch {
	case bytes >= GB:
		value = float64(bytes) / GB
		unit = "GB"
	case bytes >= MB:
		value = float64(bytes) / MB
		unit = "MB"
	case bytes >= KB:
		value = float64(bytes) / KB
		unit = "KB"
	default:
		value = float64(bytes)
		unit = "B"
	}

	return fmt.Sprintf("%.2f %s", value, unit)
}
