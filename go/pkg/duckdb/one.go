//ff:func feature=duckdb type=engine control=sequence
//ff:what Query.One — 정확히 한 행만 읽는다
package duckdb

import (
	"context"
	"database/sql"
	"fmt"
)

// One requires exactly one row. An empty result wraps sql.ErrNoRows.
func (q Query) One(ctx context.Context, root, key string, args ...any) (map[string]any, error) {
	var row map[string]any
	err := q.read(ctx, root, key, args, func(next map[string]any) error {
		if row != nil {
			return fmt.Errorf("expected one row, got multiple")
		}
		row = next
		return nil
	})
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, fmt.Errorf("duckdb %s: %w", q.Name, sql.ErrNoRows)
	}
	return row, nil
}
