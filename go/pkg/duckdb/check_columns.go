//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what checkColumns — 빈 결과도 각 열 이름과 DuckDB 자료형을 확인한다
package duckdb

import (
	"database/sql"
	"fmt"
	"strings"
)

func checkColumns(actual []*sql.ColumnType, want map[string]string) error {
	if len(actual) != len(want) {
		return fmt.Errorf("expected %d columns, got %d", len(want), len(actual))
	}
	seen := make(map[string]bool, len(actual))
	for _, col := range actual {
		name := col.Name()
		kind, ok := want[name]
		if !ok || name == "" || seen[name] {
			return fmt.Errorf("unknown or duplicate column %q", name)
		}
		if !strings.EqualFold(col.DatabaseTypeName(), kind) {
			return fmt.Errorf("column %q: expected %s, got %s", name, kind, col.DatabaseTypeName())
		}
		seen[name] = true
	}
	return nil
}
