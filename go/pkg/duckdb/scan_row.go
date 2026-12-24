//ff:func feature=duckdb type=util control=iteration dimension=1
//ff:what scanRow — 한 행을 독립된 맵으로 받는다
package duckdb

import "database/sql"

func scanRow(rows *sql.Rows, types []*sql.ColumnType) (map[string]any, error) {
	values := make([]any, len(types))
	dest := make([]any, len(types))
	for i := range dest {
		dest[i] = &values[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	row := make(map[string]any, len(types))
	for i, t := range types {
		row[t.Name()] = values[i]
	}
	return row, nil
}
