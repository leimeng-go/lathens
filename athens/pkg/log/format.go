package log

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
)

// getGCPFormatter returns a JSON formatter for Google Cloud Platform.
// getGCPFormatter 返回适用于 Google Cloud Platform 的 JSON 格式化器。
func getGCPFormatter() logrus.Formatter {
	return &logrus.JSONFormatter{
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyLevel: "severity",
			logrus.FieldKeyMsg:   "message",
			logrus.FieldKeyTime:  "timestamp",
		},
	}
}

// getDevFormatter returns a colored formatter for development environment.
// getDevFormatter 返回适用于开发环境的彩色格式化器。
func getDevFormatter() logrus.Formatter {
	return devFormatter{}
}

type devFormatter struct{}

const lightGrey = 0xffccc

func (devFormatter) Format(e *logrus.Entry) ([]byte, error) {
	var buf bytes.Buffer
	var sprintf func(format string, a ...any) string
	switch e.Level {
	case logrus.DebugLevel:
		sprintf = color.New(lightGrey).Sprintf
	case logrus.WarnLevel:
		sprintf = color.YellowString
	case logrus.ErrorLevel:
		sprintf = color.RedString
	default:
		sprintf = color.CyanString
	}
	lvl := strings.ToUpper(e.Level.String())
	buf.WriteString(sprintf(lvl))
	buf.WriteString("[" + e.Time.Format(time.Kitchen) + "]")
	buf.WriteString(": ")
	buf.WriteString(e.Message)
	buf.WriteByte('\t')
	for _, k := range sortFields(e.Data) {
		fmt.Fprintf(&buf, "%s=%s ", color.MagentaString(k), e.Data[k])
	}
	buf.WriteByte('\n')
	return buf.Bytes(), nil
}

// sortFields sorts the field keys alphabetically.
// sortFields 按字母顺序排序字段键。
func sortFields(data logrus.Fields) []string {
	keys := []string{}
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// parseFormat parses the format string and returns the appropriate formatter.
// parseFormat 解析格式字符串并返回相应的格式化器。
func parseFormat(format string) logrus.Formatter {
	if format == "json" {
		return &logrus.JSONFormatter{}
	}

	return getDevFormatter()
}
