package actions

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// LogEntry 表示一条日志记录
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
}

// LogBuffer 线程安全的日志缓冲区
type LogBuffer struct {
	entries []LogEntry
	mu      sync.RWMutex
	maxSize int
	hooks   []chan LogEntry
}

// NewLogBuffer 创建新的日志缓冲区
func NewLogBuffer(maxSize int) *LogBuffer {
	return &LogBuffer{
		entries: make([]LogEntry, 0, maxSize),
		maxSize: maxSize,
		hooks:   make([]chan LogEntry, 0),
	}
}

// Add 添加日志条目
func (lb *LogBuffer) Add(entry LogEntry) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// 添加到缓冲区
	lb.entries = append(lb.entries, entry)

	// 保持最大大小
	if len(lb.entries) > lb.maxSize {
		lb.entries = lb.entries[len(lb.entries)-lb.maxSize:]
	}

	// 通知所有监听者
	for _, hook := range lb.hooks {
		select {
		case hook <- entry:
		default:
			// 如果通道满了，跳过
		}
	}
}

// GetRecent 获取最近的日志
func (lb *LogBuffer) GetRecent(limit int) []LogEntry {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if limit <= 0 || limit > len(lb.entries) {
		limit = len(lb.entries)
	}

	start := len(lb.entries) - limit
	if start < 0 {
		start = 0
	}

	result := make([]LogEntry, limit)
	copy(result, lb.entries[start:])
	return result
}

// Subscribe 订阅实时日志
func (lb *LogBuffer) Subscribe() chan LogEntry {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	ch := make(chan LogEntry, 100)
	lb.hooks = append(lb.hooks, ch)
	return ch
}

// Unsubscribe 取消订阅
func (lb *LogBuffer) Unsubscribe(ch chan LogEntry) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	for i, hook := range lb.hooks {
		if hook == ch {
			lb.hooks = append(lb.hooks[:i], lb.hooks[i+1:]...)
			close(ch)
			break
		}
	}
}

// 全局日志缓冲区
var globalLogBuffer = NewLogBuffer(1000)

// LogrusHook 实现 logrus.Hook 接口
type LogrusHook struct {
	buffer *LogBuffer
}

// Levels 返回需要拦截的日志级别
func (h *LogrusHook) Levels() []logrus.Level {
	return []logrus.Level{
		logrus.DebugLevel,
		logrus.InfoLevel,
		logrus.WarnLevel,
		logrus.ErrorLevel,
		logrus.FatalLevel,
		logrus.PanicLevel,
	}
}

// Fire 当日志触发时调用
func (h *LogrusHook) Fire(entry *logrus.Entry) error {
	logEntry := LogEntry{
		Timestamp: entry.Time.Format(time.RFC3339),
		Level:     entry.Level.String(),
		Message:   entry.Message,
		Fields:    make(map[string]interface{}),
	}

	// 复制字段
	for k, v := range entry.Data {
		logEntry.Fields[k] = v
	}

	h.buffer.Add(logEntry)
	return nil
}

// logStreamHandler 处理日志流式推送（SSE）或返回历史日志（带 limit 参数）
// logStreamHandler handles log streaming via SSE, or returns historical logs when limit param is provided
func logStreamHandler(w http.ResponseWriter, r *http.Request) {
	limit := r.URL.Query().Get("limit")
	if limit != "" {
		l, err := strconv.Atoi(limit)
		if err != nil || l <= 0 {
			l = 100
		}
		entries := globalLogBuffer.GetRecent(l)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(entries)
		return
	}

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

	// 立即发送一个 SSE 注释以建立连接
	// Send an SSE comment immediately to establish connection
	fmt.Fprintf(w, ": connected\n\n")
	flusher.Flush()

	// 订阅实时日志
	// Subscribe to real-time log stream
	ch := globalLogBuffer.Subscribe()
	defer globalLogBuffer.Unsubscribe(ch)

	// 心跳保活，防止代理超时断开
	// Heartbeat to prevent proxy timeout
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()

	// 持续推送新日志
	// Continuously push new log entries
	for {
		select {
		case <-r.Context().Done():
			// 客户端断开连接
			// Client disconnected
			return
		case entry, ok := <-ch:
			if !ok {
				return
			}
			data, err := json.Marshal(entry)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-heartbeat.C:
			// SSE 注释作为心跳包，不会触发 onmessage
			// SSE comment as heartbeat, won't trigger onmessage
			fmt.Fprintf(w, ": heartbeat\n\n")
			flusher.Flush()
		}
	}
}
