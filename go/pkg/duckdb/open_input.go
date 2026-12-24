//ff:func feature=duckdb type=util control=sequence
//ff:what openInput — 루트 내부의 일반 파일만 열고 탐색 패턴은 거부한다
package duckdb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func openInput(root, key string) (*os.File, error) {
	if !filepath.IsLocal(key) || strings.ContainsAny(key, "*?[]") {
		return nil, fmt.Errorf("invalid file key")
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	f, err := dir.OpenFile(key, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("expected a regular input file")
	}
	return f, nil
}
