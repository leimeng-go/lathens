package log

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Logger is the main struct that any athens
// internal service should use to communicate things.
// Logger 是 Athens 内部服务用于通信的主要结构体。
type Logger struct {
	*logrus.Logger
}

// New constructs a new logger based on the
// environment and the cloud platform it is
// running on. TODO: take cloud arg and env
// to construct the correct JSON formatter.
// New 根据环境和运行的云平台构建新的日志记录器。
func New(cloudProvider string, level logrus.Level, format string) *Logger {
	l := logrus.New()
	// 设置输出到标准输出
	// Set output to stdout
	l.Out = os.Stdout

	switch cloudProvider {
	case "GCP":
		l.Formatter = getGCPFormatter()
	default:
		l.Formatter = parseFormat(format)
	}
	l.Level = level
	return &Logger{Logger: l}
}

// SystemErr Entry implementation.
// SystemErr Entry 实现。
func (l *Logger) SystemErr(err error) {
	e := &entry{Entry: logrus.NewEntry(l.Logger)}
	e.SystemErr(err)
}

// WithFields Entry implementation.
// WithFields Entry 实现。
func (l *Logger) WithFields(fields map[string]any) Entry {
	e := l.Logger.WithFields(fields)

	return &entry{e}
}

// NoOpLogger provides a Logger that does nothing.
// NoOpLogger 提供一个什么都不做的日志记录器。
func NoOpLogger() *Logger {
	return &Logger{
		Logger: &logrus.Logger{},
	}
}
