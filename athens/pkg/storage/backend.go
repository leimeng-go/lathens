package storage

// Backend is a complete storage backend (i.e. file system, database) implementation - a lister, reader and saver.
// Backend 是完整的存储后端（即文件系统、数据库）实现 - 包含列表、读取和保存功能。
type Backend interface {
	Lister
	Getter
	Saver
	Deleter
}
