//ff:func feature=duckdb type=engine control=sequence
//ff:what Query.Many — 여러 행을 순서대로 목록에 모은다
package duckdb

import "context"

// Many collects the result, returning an empty slice for no matches.
func (q Query) Many(ctx context.Context, root, key string, args ...any) ([]map[string]any, error) {
	rows := []map[string]any{}
	err := q.read(ctx, root, key, args, func(row map[string]any) error {
		rows = append(rows, row)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}
