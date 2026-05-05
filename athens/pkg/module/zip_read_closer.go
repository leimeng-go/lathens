package module

import (
	"io"
	"os"

	"athens/pkg/errors"

	"github.com/spf13/afero"
)

// zipReadCloser wraps a zip file reader and handles cleanup of temporary files.
// zipReadCloser 包装 zip 文件读取器并处理临时文件的清理。
type zipReadCloser struct {
	zip    io.ReadCloser
	fs     afero.Fs
	goPath string
}

// Close closes the zip file handle and clears up disk space used by the underlying disk ref.
// It is the caller's responsibility to call this method to free up utilized disk space.
// Close 关闭 zip 文件句柄并清理底层磁盘引用使用的磁盘空间。
// 调用者负责调用此方法来释放已使用的磁盘空间。
func (rc *zipReadCloser) Close() error {
	_ = rc.zip.Close()
	return clearFiles(rc.fs, rc.goPath)
}

func (rc *zipReadCloser) Read(p []byte) (n int, err error) {
	return rc.zip.Read(p)
}

// clearFiles deletes all data from the given fs at path root.
// This function must be called when zip is closed to cleanup the entire GOPATH created by the diskref.
// clearFiles 删除给定文件系统中指定路径根目录下的所有数据。
// 当 zip 关闭时必须调用此函数来清理由 diskref 创建的整个 GOPATH。
func clearFiles(fs afero.Fs, root string) error {
	const op errors.Op = "module.ClearFiles"
	// This is required because vgo ensures dependencies are read-only
	// See https://github.com/golang/go/issues/24111 and
	// https://go-review.googlesource.com/c/vgo/+/96978
	walkFn := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return fs.Chmod(path, 0o770)
	}
	err := afero.Walk(fs, root, walkFn)
	if err != nil {
		return errors.E(op, err)
	}
	err = fs.RemoveAll(root)
	if err != nil {
		return errors.E(op, err)
	}
	return nil
}
