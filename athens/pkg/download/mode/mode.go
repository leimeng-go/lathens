package mode

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"athens/pkg/errors"

	"github.com/hashicorp/hcl2/gohcl"
	"github.com/hashicorp/hcl2/hclparse"
	"athens/pkg/paths"
)

// Mode specifies the behavior of what to do
// when a module is not found in storage.
// Mode 指定当模块在存储中未找到时的行为。
type Mode string

// DownloadMode constants. For more information see config.dev.toml.
const (
	Sync            Mode = "sync"
	Async           Mode = "async"
	Redirect        Mode = "redirect"
	AsyncRedirect   Mode = "async_redirect"
	None            Mode = "none"
	downloadModeErr      = "download mode is not set"
	invalidModeErr       = "unrecognized download mode: %s"
)

// DownloadFile represents a custom HCL format of
// how to handle module@version requests that are
// not found in storage.
// DownloadFile 表示自定义 HCL 格式，用于处理在存储中未找到的 module@version 请求。
type DownloadFile struct {
	Mode        Mode            `hcl:"mode"`
	DownloadURL string          `hcl:"downloadURL"`
	Paths       []*DownloadPath `hcl:"download,block"`
}

// DownloadPath represents a custom Mode for
// a matching path.
// DownloadPath 表示匹配路径的自定义模式。
type DownloadPath struct {
	Pattern     string `hcl:"pattern,label"`
	Mode        Mode   `hcl:"mode"`
	DownloadURL string `hcl:"downloadURL,optional"`
}

// NewFile takes a mode and returns a DownloadFile.
// Mode can be one of the constants declared above
// or a custom HCL file. To pass a custom HCL file,
// you can either point to a file path by passing
// file:/path/to/file OR custom:<base64-encoded-hcl>
// directly.
// NewFile 接收一个模式并返回 DownloadFile。
// 模式可以是上面声明的常量之一，也可以是自定义 HCL 文件。
// 要传递自定义 HCL 文件，你可以通过传递 file:/path/to/file
// 或 custom:<base64-encoded-hcl> 直接指向文件路径。
func NewFile(m Mode, downloadURL string) (*DownloadFile, error) {
	const op errors.Op = "downloadMode.NewFile"

	if m == "" {
		return nil, errors.E(op, downloadModeErr)
	}

	if strings.HasPrefix(string(m), "file:") {
		filePath := string(m[5:])
		bts, err := os.ReadFile(filepath.Clean(filePath))
		if err != nil {
			return nil, err
		}
		return parseFile(bts)
	} else if strings.HasPrefix(string(m), "custom:") {
		bts, err := base64.StdEncoding.DecodeString(string(m[7:]))
		if err != nil {
			return nil, err
		}
		return parseFile(bts)
	}

	switch m {
	case Sync, Async, Redirect, AsyncRedirect, None:
		return &DownloadFile{Mode: m, DownloadURL: downloadURL}, nil
	default:
		return nil, errors.E(op, errors.KindBadRequest, fmt.Sprintf(invalidModeErr, m))
	}
}

// parseFile parses an HCL file according to the
// DownloadMode spec.
// parseFile 根据 DownloadMode 规范解析 HCL 文件。
func parseFile(file []byte) (*DownloadFile, error) {
	const op errors.Op = "downloadmode.parseFile"
	f, dig := hclparse.NewParser().ParseHCL(file, "config.hcl")
	if dig.HasErrors() {
		return nil, errors.E(op, dig.Error())
	}
	var df DownloadFile
	dig = gohcl.DecodeBody(f.Body, nil, &df)
	if dig.HasErrors() {
		return nil, errors.E(op, dig.Error())
	}
	if err := df.validate(); err != nil {
		return nil, errors.E(op, err)
	}
	return &df, nil
}

func (d *DownloadFile) validate() error {
	const op errors.Op = "downloadMode.validate"
	for _, p := range d.Paths {
		switch p.Mode {
		case Sync, Async, Redirect, AsyncRedirect, None:
		default:
			return errors.E(op, fmt.Errorf("unrecognized mode for %v: %v", p.Pattern, p.Mode))
		}
	}
	return nil
}

// Match returns the Mode that matches the given
// module. A pattern is prioritized by order in
// which it appears in the HCL file, while the
// default Mode will be returned if no patterns
// exist or match.
// Match 返回匹配给定模块的模式。
// 模式按其在 HCL 文件中出现的顺序优先，如果没有模式存在或匹配，
// 则返回默认模式。
func (d *DownloadFile) Match(mod string) Mode {
	for _, p := range d.Paths {
		if paths.MatchesPattern(p.Pattern, mod) {
			return p.Mode
		}
	}
	return d.Mode
}

// URL returns the redirect URL that applies
// to the given module. If no pattern matches,
// the top level downloadURL is returned.
// URL 返回适用于给定模块的重定向 URL。
// 如果没有模式匹配，则返回顶层 downloadURL。
func (d *DownloadFile) URL(mod string) string {
	for _, p := range d.Paths {
		if paths.MatchesPattern(p.Pattern, mod) {
			if p.DownloadURL != "" {
				return p.DownloadURL
			}
		}
	}
	return d.DownloadURL
}
