//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what limitAccess — 열린 파일 디스크립터만 허용하고 DuckDB 외부 접근 설정을 잠근다
package duckdb

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
)

func limitAccess(ctx context.Context, conn *sql.Conn, fd uintptr) (string, error) {
	// Never give DuckDB a caller path to reopen after the root check.
	path := fmt.Sprintf("/proc/self/fd/%d", fd)
	if runtime.GOOS == "darwin" {
		path = fmt.Sprintf("/dev/fd/%d", fd)
	}
	// Only a numeric file descriptor enters the SET statement. The SELECT
	// always receives its file and all user values as bound parameters.
	for _, stmt := range []string{
		"SET allowed_paths=['" + path + "']",
		"SET enable_external_access=false",
		"SET lock_configuration=true",
	} {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			return "", err
		}
	}
	return path, nil
}
