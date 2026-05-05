package paths

import (
	"fmt"
	"unicode/utf8"

	"athens/pkg/errors"
)

// DecodePath returns the module path of the given safe encoding.
// It fails if the encoding is invalid or encodes an invalid path.
// DecodePath 返回给定安全编码的模块路径。
// 如果编码无效或编码了无效路径，则返回错误。
func DecodePath(encoding string) (path string, err error) {
	const op errors.Op = "paths.DecodePath"
	path, ok := decodeString(encoding)
	if !ok {
		return "", errors.E(op, fmt.Sprintf("invalid module path encoding %q", encoding))
	}

	return path, nil
}

// Ripped from cmd/go.
// 从 cmd/go 中复制。
// decodeString 解码 Go 模块路径的安全编码，将编码后的路径还原为原始路径。
// Go 模块路径编码规则：大写字母用 !+小写 表示，如 !s 表示 S。
// 返回解码后的字符串和是否解码成功。
func decodeString(encoding string) (string, bool) {
	//nolint:prealloc
	var buf []byte

	bang := false
	for _, r := range encoding {
		// 拒绝非 ASCII 字符（>= 0x80）
		if r >= utf8.RuneSelf {
			return "", false
		}
		// 如果上一个字符是 '!'，当前字符需要转成大写
		if bang {
			bang = false
			// 必须是 a-z 才能转成大写 A-Z
			if r < 'a' || 'z' < r {
				return "", false
			}
			buf = append(buf, byte(r+'A'-'a'))
			continue
		}
		// 遇到 '!' 设置标记，处理下一个字符
		if r == '!' {
			bang = true
			continue
		}
		// 原始路径中不能有大写字母（必须编码）
		if 'A' <= r && r <= 'Z' {
			return "", false
		}
		// 普通小写字符，直接追加
		buf = append(buf, byte(r))
	}
	// 不能以 '!' 结尾（未完成的转义）
	if bang { 
		return "", false
	}
	return string(buf), true
}
