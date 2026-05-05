package storage

// Reader lists all module versions and gets a specific one from the underlying backend.
// Reader 列出所有模块版本并从底层后端获取特定版本。
type Reader struct {
	Lister
	Getter
	Checker
}
