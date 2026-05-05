package errors

import (
	"errors"
	"fmt"
	"net/http"
	"runtime"

	"github.com/sirupsen/logrus"
)

// Kind enums.
// 错误类型枚举，使用 HTTP 状态码表示不同类型的错误。
const (
	KindNotFound       = http.StatusNotFound            // Not Found - 资源未找到
	KindBadRequest     = http.StatusBadRequest          // Bad Request - 请求参数错误
	KindUnexpected     = http.StatusInternalServerError // Internal Server Error - 服务器内部错误
	KindAlreadyExists  = http.StatusConflict            // Conflict - 资源已存在
	KindRateLimit      = http.StatusTooManyRequests     // Too Many Requests - 请求频率限制
	KindNotImplemented = http.StatusNotImplemented      // Not Implemented - 功能未实现
	KindRedirect       = http.StatusMovedPermanently    // Moved Permanently - 重定向
	KindGatewayTimeout = http.StatusGatewayTimeout      // Gateway Timeout - 网关超时
)

// Error is an Athens system error.
// It carries information and behavior
// as to what caused this error so that
// callers can implement logic around it.
// Error 是 Athens 系统的错误类型。
// 它携带了关于导致该错误原因的信息和行为，
// 以便调用者可以围绕它实现相应的处理逻辑。
type Error struct {
	// Kind categories Athens errors into a smaller
	// subset of errors. This way we can generalize
	// what an error really is: such as "not found",
	// "bad request", etc. The official categories
	// are HTTP status code but the ones we use are
	// imported into this package.
	// Kind 将 Athens 错误分类为更小的错误子集。
	// 这样我们可以概括错误到底是什么：比如"未找到"、"请求错误"等。
	// 官方分类使用 HTTP 状态码，但我们使用的分类已导入到本包中。
	Kind     int          // Kind - 错误类型（HTTP 状态码）
	Op       Op           // Op - 操作名称
	Module   M            // Module - 模块名称
	Version  V            // Version - 模块版本
	Err      error        // Err - 底层错误
	Severity logrus.Level // Severity - 日志级别
}

// Error returns the underlying error's
// string message. The logger takes care
// of filling out the stack levels and
// extra information.
// Error 返回底层错误的字符串消息。
// 日志记录器负责填充堆栈层级和额外信息。
func (e Error) Error() string {
	return e.Err.Error()
}

// Unwrap returns the wrapped error for errors.Is and errors.As chaining.
// Unwrap 返回被包装的错误，支持 errors.Is 和 errors.As 链式解包。
func (e Error) Unwrap() error { return e.Err }

// Is is a shorthand for checking an error against a kind.
// Is 是检查错误是否属于某种类型的简写方法。
func Is(err error, kind int) bool {
	if err == nil {
		return false
	}
	return Kind(err) == kind
}

// IsErr is a convenience wrapper around the std library errors.Is.
// IsErr 是标准库 errors.Is 的便捷包装。
func IsErr(err, target error) bool {
	return errors.Is(err, target)
}

// AsErr is a convenience wrapper around the std library errors.As.
// AsErr 是标准库 errors.As 的便捷包装。
func AsErr(err error, target any) bool {
	return errors.As(err, target)
}

// Op describes any independent function or
// method in Athens. A series of operations
// forms a more readable stack trace.
// Op 描述 Athens 中任何独立的函数或方法。
// 一系列操作形成更易读的堆栈跟踪。
type Op string

// String returns the string representation of Op.
// String 返回 Op 的字符串表示。
func (o Op) String() string {
	return string(o)
}

// M represents a module in an error
// this is so that we can distinguish
// a module from a regular error string or version.
// M 表示错误中的模块。
// 这样我们可以将模块与常规错误字符串或版本区分开。
type M string

// V represents a module version in an error.
// V 表示错误中的模块版本。
type V string

// E is a helper function to construct an Error type
// Operation always comes first, module path and version
// come second, they are optional. Args must have at least
// an error or a string to describe what exactly went wrong.
// You can optionally pass a Logrus severity to indicate
// the log level of an error based on the context it was constructed in.
// E 是构建 Error 类型的辅助函数。
// 操作名称始终放在第一位，模块路径和版本放在第二位（可选）。
// 参数必须至少包含一个错误或字符串来描述具体出了什么问题。
// 可以可选地传入 Logrus 严重级别，以根据构建错误的上下文指示日志级别。
func E(op Op, args ...any) error {
	e := Error{Op: op}
	if len(args) == 0 {
		msg := "errors.E called with 0 args"
		_, file, line, ok := runtime.Caller(1)
		if ok {
			msg = fmt.Sprintf("%v - %v:%v", msg, file, line)
		}
		e.Err = errors.New(msg)
	}
	for _, a := range args {
		switch a := a.(type) {
		case error:
			e.Err = a
		case string:
			e.Err = errors.New(a)
		case M:
			e.Module = a
		case V:
			e.Version = a
		case logrus.Level:
			e.Severity = a
		case int:
			e.Kind = a
		}
	}
	if e.Err == nil {
		e.Err = errors.New(KindText(e))
	}
	return e
}

// Severity returns the log level of an error
// if none exists, then the level is Error because
// it is an unexpected.
// Severity 返回错误的日志级别。
// 如果不存在，则级别为 Error，因为它是意外的错误。
func Severity(err error) logrus.Level {
	var e Error
	if !errors.As(err, &e) {
		return logrus.ErrorLevel
	}

	// if there's no severity (0 is Panic level in logrus
	// which we should not use since cloud providers only have
	// debug, info, warn, and error) then look for the
	// child's severity.
	// 如果没有设置严重级别（在 logrus 中 0 是 Panic 级别，
	// 我们不应该使用它，因为云提供商只有 debug、info、warn 和 error），
	// 则查找子错误的严重级别。
	if e.Severity < logrus.ErrorLevel {
		return Severity(e.Err)
	}

	return e.Severity
}

// Expect is a helper that returns an Info level
// if the error has the expected kind, otherwise
// it returns an Error level.
// Expect 是一个辅助函数，如果错误具有预期的类型则返回 Info 级别，否则返回 Error 级别。
func Expect(err error, kinds ...int) logrus.Level {
	for _, kind := range kinds {
		if Kind(err) == kind {
			return logrus.InfoLevel
		}
	}
	return logrus.ErrorLevel
}

// Kind recursively searches for the
// first error kind it finds.
// Kind 递归搜索找到的第一个错误类型。
func Kind(err error) int {
	var e Error
	if !errors.As(err, &e) {
		return KindUnexpected
	}

	if e.Kind != 0 {
		return e.Kind
	}

	return Kind(e.Err)
}

// KindText returns a friendly string
// of the Kind type. Since we use http
// status codes to represent error kinds,
// this method just deferrs to the net/http
// text representations of statuses.
// KindText 返回 Kind 类型的友好字符串。
// 由于我们使用 HTTP 状态码来表示错误类型，
// 此方法直接委托给 net/http 的状态文本表示。
func KindText(err error) string {
	return http.StatusText(Kind(err))
}

// Ops aggregates the error's operation
// with all the embedded errors' operations.
// This way you can construct a queryable
// stack trace.
// Ops 聚合错误的操作与所有嵌入错误的操作。
// 这样你可以构建一个可查询的堆栈跟踪。
func Ops(err Error) []Op {
	ops := []Op{err.Op}
	for {
		//nolint:errorlint // We iterate the errors anyway.
		embeddedErr, ok := err.Err.(Error)
		if !ok {
			break
		}

		ops = append(ops, embeddedErr.Op)
		err = embeddedErr
	}

	return ops
}
