package errors

// IsNotFoundErr helper function for KindNotFound.
// IsNotFoundErr KindNotFound 的辅助函数。
func IsNotFoundErr(err error) bool {
	return Kind(err) == KindNotFound
}
