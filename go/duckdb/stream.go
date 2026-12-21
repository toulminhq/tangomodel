//ff:func feature=duckdb type=engine control=sequence
//ff:what Query.Stream — TANGDOWN Each에 한 번 소비하는 조회 스트림을 제공한다
package duckdb

import (
	"context"
	"fmt"
	"sync/atomic"
)

// Stream opens the file on first consumption. The return value has the
// signature accepted by TANGDOWN Each. DuckDB can still materialize results.
func (q Query) Stream(root, key string, args ...any) func(context.Context, func(any) error) error {
	var used atomic.Bool
	return func(ctx context.Context, yield func(any) error) error {
		if !used.CompareAndSwap(false, true) {
			return fmt.Errorf("duckdb %s: stream already consumed", q.Name)
		}
		return q.read(ctx, root, key, args, func(row map[string]any) error { return yield(row) })
	}
}
