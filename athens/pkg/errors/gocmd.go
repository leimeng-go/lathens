package errors

import (
	"strings"
)

// IsRepoNotFoundErr returns true if the Go command line
// hints at a repository not found.
// IsRepoNotFoundErr 如果 Go 命令行提示仓库未找到，则返回 true。
func IsRepoNotFoundErr(err error) bool {
	return strings.Contains(err.Error(), "remote: Repository not found")
}
