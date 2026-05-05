package storage

import "io"

// Version represents a version of a module and contains .mod file, a .info file and zip file of a specific version.
// Version 表示模块的一个版本，包含 .mod 文件、.info 文件和特定版本的 zip 文件。
type Version struct {
	Mod    []byte
	Zip    io.ReadCloser
	Info   []byte
	Semver string
}
